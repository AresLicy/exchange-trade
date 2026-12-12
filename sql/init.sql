-- ============================================================
-- Order Service - PostgreSQL schema
-- Target database: order_service
--
-- The database name "order" is not recommended because ORDER is a SQL
-- keyword. Create/connect to order_service before running this migration.
-- This service owns the user-facing order lifecycle and query model.
-- ============================================================

BEGIN;

-- PostgreSQL does not update updated_at automatically.
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$;

-- ============================================================
-- 1. User-facing order aggregate (authoritative order record)
-- ============================================================
CREATE TABLE IF NOT EXISTS orders (
    order_id VARCHAR(64) PRIMARY KEY,

    client_order_id VARCHAR(64),
    idempotency_key VARCHAR(128),
    request_id VARCHAR(96),

    user_id VARCHAR(64) NOT NULL,
    account_id VARCHAR(64) NOT NULL,

    symbol VARCHAR(32) NOT NULL,
    side VARCHAR(8) NOT NULL,
    position_side VARCHAR(16) NOT NULL DEFAULT 'BOTH',
    order_type VARCHAR(16) NOT NULL,
    time_in_force VARCHAR(8) NOT NULL,
    margin_mode VARCHAR(16) NOT NULL DEFAULT 'ISOLATED',
    self_trade_prevention VARCHAR(24) NOT NULL DEFAULT 'CANCEL_MAKER',

    price NUMERIC(30, 12),
    quantity NUMERIC(30, 12) NOT NULL,
    filled_quantity NUMERIC(30, 12) NOT NULL DEFAULT 0,
    remaining_quantity NUMERIC(30, 12)
        GENERATED ALWAYS AS (quantity - filled_quantity) STORED,
    filled_quote_amount NUMERIC(38, 18) NOT NULL DEFAULT 0,
    average_fill_price NUMERIC(30, 12),

    reduce_only BOOLEAN NOT NULL DEFAULT FALSE,
    order_source VARCHAR(16) NOT NULL DEFAULT 'NORMAL',

    risk_reservation_id VARCHAR(64),
    liquidation_id VARCHAR(64),

    -- PENDING_RISK -> PENDING_MATCHING -> ACCEPTED -> PARTIALLY_FILLED/FILLED
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING_RISK',
    status_reason VARCHAR(255),

    expire_at TIMESTAMPTZ,
    risk_approved_at TIMESTAMPTZ,
    submitted_to_matching_at TIMESTAMPTZ,
    accepted_at TIMESTAMPTZ,
    filled_at TIMESTAMPTZ,
    canceled_at TIMESTAMPTZ,
    expired_at TIMESTAMPTZ,
    rejected_at TIMESTAMPTZ,

    -- Last matching event applied to this order. Used for stale-event checks.
    last_matching_sequence BIGINT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version BIGINT NOT NULL DEFAULT 1,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,

    CONSTRAINT ck_orders_side
        CHECK (side IN ('BUY', 'SELL')),

    CONSTRAINT ck_orders_position_side
        CHECK (position_side IN ('BOTH', 'LONG', 'SHORT')),

    CONSTRAINT ck_orders_type
        CHECK (order_type IN ('MARKET', 'LIMIT')),

    CONSTRAINT ck_orders_time_in_force
        CHECK (time_in_force IN ('GTC', 'IOC', 'FOK', 'GTD')),

    CONSTRAINT ck_orders_margin_mode
        CHECK (margin_mode IN ('ISOLATED', 'CROSS')),

    CONSTRAINT ck_orders_stp
        CHECK (
            self_trade_prevention IN (
                'NONE',
                'CANCEL_MAKER',
                'CANCEL_TAKER',
                'CANCEL_BOTH'
            )
        ),

    CONSTRAINT ck_orders_source
        CHECK (order_source IN ('NORMAL', 'LIQUIDATION', 'SYSTEM', 'ADL')),

    CONSTRAINT ck_orders_status
        CHECK (
            status IN (
                'PENDING_RISK',
                'RISK_REJECTED',
                'PENDING_MATCHING',
                'ACCEPTED',
                'PARTIALLY_FILLED',
                'FILLED',
                'CANCEL_PENDING',
                'CANCELED',
                'EXPIRED',
                'REJECTED'
            )
        ),

    CONSTRAINT ck_orders_quantity
        CHECK (quantity > 0),

    CONSTRAINT ck_orders_filled_quantity
        CHECK (filled_quantity >= 0 AND filled_quantity <= quantity),

    CONSTRAINT ck_orders_filled_quote_amount
        CHECK (filled_quote_amount >= 0),

    CONSTRAINT ck_orders_average_fill_price
        CHECK (average_fill_price IS NULL OR average_fill_price > 0),

    CONSTRAINT ck_orders_price
        CHECK (
            (order_type = 'LIMIT' AND price IS NOT NULL AND price > 0)
            OR
            (order_type = 'MARKET' AND price IS NULL)
        ),

    CONSTRAINT ck_orders_market_tif
        CHECK (order_type <> 'MARKET' OR time_in_force IN ('IOC', 'FOK')),

    CONSTRAINT ck_orders_gtd_expire_at
        CHECK (
            (time_in_force = 'GTD' AND expire_at IS NOT NULL)
            OR time_in_force <> 'GTD'
        ),

    CONSTRAINT ck_orders_liquidation_reduce_only
        CHECK (order_source <> 'LIQUIDATION' OR reduce_only = TRUE),

    CONSTRAINT ck_orders_liquidation_id
        CHECK (order_source <> 'LIQUIDATION' OR liquidation_id IS NOT NULL),

    CONSTRAINT ck_orders_version
        CHECK (version > 0),

    CONSTRAINT ck_orders_last_matching_sequence
        CHECK (last_matching_sequence IS NULL OR last_matching_sequence >= 0)
);

DROP TRIGGER IF EXISTS trg_orders_set_updated_at ON orders;
CREATE TRIGGER trg_orders_set_updated_at
BEFORE UPDATE ON orders
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE UNIQUE INDEX IF NOT EXISTS uq_orders_user_client_order_id
ON orders (user_id, client_order_id)
WHERE client_order_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_orders_user_idempotency_key
ON orders (user_id, idempotency_key)
WHERE idempotency_key IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_orders_user_history
ON orders (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_orders_user_symbol_history
ON orders (user_id, symbol, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_orders_account_history
ON orders (account_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_orders_user_open
ON orders (user_id, symbol, created_at DESC)
WHERE status IN (
    'PENDING_RISK',
    'PENDING_MATCHING',
    'ACCEPTED',
    'PARTIALLY_FILLED',
    'CANCEL_PENDING'
);

CREATE INDEX IF NOT EXISTS idx_orders_risk_reservation
ON orders (risk_reservation_id)
WHERE risk_reservation_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_orders_liquidation
ON orders (liquidation_id, created_at DESC)
WHERE liquidation_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_orders_expiration
ON orders (expire_at)
WHERE time_in_force = 'GTD'
  AND status IN ('PENDING_MATCHING', 'ACCEPTED', 'PARTIALLY_FILLED');

-- ============================================================
-- 2. User-facing fill projection
-- Populated from matching.trade.executed.v1.
-- One trade normally creates two rows across the system: maker and taker.
-- ============================================================
CREATE TABLE IF NOT EXISTS order_fills (
    fill_id VARCHAR(64) PRIMARY KEY,
    trade_id VARCHAR(64) NOT NULL,
    order_id VARCHAR(64) NOT NULL,

    user_id VARCHAR(64) NOT NULL,
    account_id VARCHAR(64) NOT NULL,
    symbol VARCHAR(32) NOT NULL,
    side VARCHAR(8) NOT NULL,
    position_side VARCHAR(16) NOT NULL DEFAULT 'BOTH',
    liquidity_role VARCHAR(8) NOT NULL,

    price NUMERIC(30, 12) NOT NULL,
    quantity NUMERIC(30, 12) NOT NULL,
    quote_amount NUMERIC(38, 18)
        GENERATED ALWAYS AS (price * quantity) STORED,

    matching_sequence BIGINT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,

    CONSTRAINT fk_order_fills_order
        FOREIGN KEY (order_id) REFERENCES orders (order_id),

    CONSTRAINT uq_order_fills_trade_order
        UNIQUE (trade_id, order_id),

    CONSTRAINT ck_order_fills_side
        CHECK (side IN ('BUY', 'SELL')),

    CONSTRAINT ck_order_fills_position_side
        CHECK (position_side IN ('BOTH', 'LONG', 'SHORT')),

    CONSTRAINT ck_order_fills_role
        CHECK (liquidity_role IN ('MAKER', 'TAKER')),

    CONSTRAINT ck_order_fills_price
        CHECK (price > 0),

    CONSTRAINT ck_order_fills_quantity
        CHECK (quantity > 0),

    CONSTRAINT ck_order_fills_matching_sequence
        CHECK (matching_sequence >= 0)
);

CREATE INDEX IF NOT EXISTS idx_order_fills_order
ON order_fills (order_id, occurred_at, matching_sequence);

CREATE INDEX IF NOT EXISTS idx_order_fills_user_history
ON order_fills (user_id, occurred_at DESC);

CREATE INDEX IF NOT EXISTS idx_order_fills_account_history
ON order_fills (account_id, occurred_at DESC);

CREATE INDEX IF NOT EXISTS idx_order_fills_symbol_history
ON order_fills (symbol, occurred_at DESC);

-- ============================================================
-- 3. Order status audit history
-- ============================================================
CREATE TABLE IF NOT EXISTS order_status_history (
    history_id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    order_id VARCHAR(64) NOT NULL,

    from_status VARCHAR(32),
    to_status VARCHAR(32) NOT NULL,
    reason_code VARCHAR(64),
    reason_message VARCHAR(255),

    -- USER / RISK_SERVICE / MATCHING_SERVICE / SYSTEM
    changed_by VARCHAR(32) NOT NULL,
    event_id VARCHAR(96),
    correlation_id VARCHAR(96),
    matching_sequence BIGINT,

    changed_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    metadata JSONB NOT NULL DEFAULT '{}'::JSONB,

    CONSTRAINT fk_order_status_history_order
        FOREIGN KEY (order_id) REFERENCES orders (order_id),

    CONSTRAINT ck_order_status_history_changed_by
        CHECK (
            changed_by IN (
                'USER',
                'ORDER_SERVICE',
                'RISK_SERVICE',
                'MATCHING_SERVICE',
                'LIQUIDATION_SERVICE',
                'SYSTEM'
            )
        ),

    CONSTRAINT ck_order_status_history_matching_sequence
        CHECK (matching_sequence IS NULL OR matching_sequence >= 0)
);

CREATE INDEX IF NOT EXISTS idx_order_status_history_order
ON order_status_history (order_id, changed_at, history_id);

CREATE UNIQUE INDEX IF NOT EXISTS uq_order_status_history_event
ON order_status_history (event_id, order_id, to_status)
WHERE event_id IS NOT NULL;

-- ============================================================
-- 4. Consumer Inbox
-- Idempotency boundary for received risk/matching events.
-- ============================================================
CREATE TABLE IF NOT EXISTS inbox_messages (
    message_id VARCHAR(96) PRIMARY KEY,
    source VARCHAR(64) NOT NULL,
    event_type VARCHAR(128) NOT NULL,
    event_version INTEGER NOT NULL DEFAULT 1,
    correlation_id VARCHAR(96),

    aggregate_type VARCHAR(32),
    aggregate_id VARCHAR(64),
    partition_key VARCHAR(64),

    payload JSONB NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'PROCESSING',
    retry_count INTEGER NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMPTZ,

    received_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    processed_at TIMESTAMPTZ,
    failed_at TIMESTAMPTZ,

    error_code VARCHAR(64),
    error_message TEXT,

    CONSTRAINT ck_order_inbox_event_version
        CHECK (event_version > 0),

    CONSTRAINT ck_order_inbox_status
        CHECK (
            status IN (
                'PROCESSING',
                'PROCESSED',
                'RETRY_PENDING',
                'FAILED'
            )
        ),

    CONSTRAINT ck_order_inbox_retry_count
        CHECK (retry_count >= 0)
);

CREATE INDEX IF NOT EXISTS idx_order_inbox_retry
ON inbox_messages (next_retry_at, received_at)
WHERE status = 'RETRY_PENDING';

CREATE INDEX IF NOT EXISTS idx_order_inbox_aggregate
ON inbox_messages (aggregate_type, aggregate_id, received_at DESC)
WHERE aggregate_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_order_inbox_correlation
ON inbox_messages (correlation_id)
WHERE correlation_id IS NOT NULL;

-- ============================================================
-- 5. Transactional Outbox
-- Written in the same transaction as orders/order_fills changes.
-- ============================================================
CREATE TABLE IF NOT EXISTS outbox_events (
    event_id VARCHAR(96) PRIMARY KEY,
    event_type VARCHAR(128) NOT NULL,
    event_version INTEGER NOT NULL DEFAULT 1,

    aggregate_type VARCHAR(32) NOT NULL,
    aggregate_id VARCHAR(64) NOT NULL,
    partition_key VARCHAR(64),
    correlation_id VARCHAR(96),

    exchange_name VARCHAR(128) NOT NULL DEFAULT 'perpetual.events',
    routing_key VARCHAR(128) NOT NULL,
    payload JSONB NOT NULL,

    status VARCHAR(24) NOT NULL DEFAULT 'PENDING',
    retry_count INTEGER NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMPTZ,

    occurred_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    published_at TIMESTAMPTZ,
    last_attempt_at TIMESTAMPTZ,

    error_code VARCHAR(64),
    error_message TEXT,

    CONSTRAINT ck_order_outbox_event_version
        CHECK (event_version > 0),

    CONSTRAINT ck_order_outbox_status
        CHECK (
            status IN (
                'PENDING',
                'PUBLISHING',
                'PUBLISHED',
                'RETRY_PENDING',
                'FAILED'
            )
        ),

    CONSTRAINT ck_order_outbox_retry_count
        CHECK (retry_count >= 0)
);

CREATE INDEX IF NOT EXISTS idx_order_outbox_publishable
ON outbox_events (next_retry_at, created_at)
WHERE status IN ('PENDING', 'RETRY_PENDING');

CREATE INDEX IF NOT EXISTS idx_order_outbox_aggregate
ON outbox_events (aggregate_type, aggregate_id, created_at);

CREATE INDEX IF NOT EXISTS idx_order_outbox_correlation
ON outbox_events (correlation_id)
WHERE correlation_id IS NOT NULL;

COMMIT;
