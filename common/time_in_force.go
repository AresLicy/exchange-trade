package common

type TimeInForce string

const (
	TimeInForceGTC TimeInForce = "GTC" // GTC
	TimeInForceIOC TimeInForce = "IOC" // IOC
	TimeInForceFOK TimeInForce = "FOK" // FOK
	TimeInForceGTD TimeInForce = "GTD" // GTD
)
