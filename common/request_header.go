package common

type RequestHeader struct {
	UserID         string `json:"user_id"`
	AccountID      string `json:"account_id"`
	IdempotencyKey string `json:"idempotency_key"`
	RequestID      string `json:"request_id"`
}
