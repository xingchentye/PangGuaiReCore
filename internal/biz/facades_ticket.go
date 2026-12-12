package biz

import "github.com/xingchentye/PangGuaiReCore/internal/trade"

// TicketList 小票账户列表（/tokenCoin/userTokenCoins）。
func (e *Core) TicketList(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathTicketList)
}

// TicketSku 小票套餐/商品（/tokenCoin/goods）。
func (e *Core) TicketSku(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathTicketSku)
}

// CreateVirtualOrder 创建小票充值虚拟订单（/order/createVirtual）
func (e *Core) CreateVirtualOrder(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathCreateVirtualOrder)
}

// PayPreBalance 预结算（/pay/preBalance）。
func (e *Core) PayPreBalance(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathPayPreBalance)
}

// PayWithBalance 余额/小票支付（/pay/withBalance）。
func (e *Core) PayWithBalance(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathPayWithBalance)
}

// OrderVipDetail 虚拟订单详情（/order/vip/detail）。
func (e *Core) OrderVipDetail(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathOrderVipDetail)
}
