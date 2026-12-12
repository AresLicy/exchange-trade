package paramcheck

import "order-service/common"

// func PairValid(pair string) bool {
// 	return true
// }

func SideValid(pair string) bool {

	return true
}

func PositionSideValid(pair string) bool {

	return true
}

func OrderTypeValid(pair string) bool {

	return true
}

func IsTimeInForceValid(tif string) bool {
	switch tif {
	case string(common.TimeInForceGTC),
		string(common.TimeInForceIOC),
		string(common.TimeInForceFOK),
		string(common.TimeInForceGTD):
		return true
	}
	return false
}

func MarginModeValid(pair string) bool {

	return true
}

func SelfTradePreventionValid(pair string) bool {

	return true
}

func PriceValid(pair string) bool {
	return true
}

func QuantityValid(pair string) bool {
	return true
}
