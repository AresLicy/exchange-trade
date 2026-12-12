-- post.lua
-- wrk.method = "POST"
-- wrk.method = "GET"
-- wrk.path = "/order/v1/order?user_id=1&client_id=1"
-- wrk.path = "/order/v1/order"
-- wrk.headers["Content-Type"] = "application/json"

-- 完全复制你的 curl 请求体
-- body = [[
-- {
--     "account_id": "ACC20260905001",
--     "symbol": "BTCUSDT",
--     "side": "BUY",
--     "position_side": "LONG",
--     "order_type": "MARKET",
--     "time_in_force": "GTC",
--     "quantity": 1.5,
--     "user_id": "123"
-- }
-- ]]

request = function()
    -- return wrk.format("POST", nil, nil, body)
     return wrk.format("GET", "/order/v1/order?user_id=2096337256598999040&client_id=client00001", nil, nil)
end