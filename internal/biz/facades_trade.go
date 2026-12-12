package biz

import (
	"github.com/xingchentye/PangGuaiReCore/internal/device"
	"github.com/xingchentye/PangGuaiReCore/internal/trade"
)

// TradeCreate 生成订单并取支付参数（风控）。
func (e *Core) TradeCreate(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	data, cerr := e.do(req, trade.PathTradeCreate, true, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// AfterPay 支付结果回查。
func (e *Core) AfterPay(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	data, cerr := e.do(req, trade.PathAfterPay, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// AfterPaySettle 后付结算：发起/获取后付结算单（/order/afterPay/cre）
func (e *Core) AfterPaySettle(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	e.fillAfterPaySettleDefaults(req)
	data, cerr := e.do(req, trade.PathAfterPay, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// PayStatus 支付/结算状态回查（/order/pay_status）。
func (e *Core) PayStatus(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathOrderPayStatus)
}

// TradePreview 价格预览（/trade/preview/v4）。
func (e *Core) TradePreview(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathTradePreview)
}

// OrderStart 前付费设备重发/触发启动（/trade/order/start）。
func (e *Core) OrderStart(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathOrderStart)
}

// PayUnifyPrePay 统一预支付（/pay/unify/prePay）。
func (e *Core) PayUnifyPrePay(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathPayUnifyPrePay)
}

// PayUnifyPay 钱包余额支付（/pay/unify/pay，payType=2）。
func (e *Core) PayUnifyPay(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathPayUnifyPay)
}

// UserBalance 余额与积分查询（/user/balance）。
func (e *Core) UserBalance(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathUserBalance)
}

// ChargeUrl 充值 H5 换链（/common/charge/url）。
func (e *Core) ChargeUrl(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathCommonChargeUrl)
}

// OrderList 订单列表（/order/list）。
func (e *Core) OrderList(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathOrderList)
}

// OrderDetail 订单详情（/order/detail）。
func (e *Core) OrderDetail(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathOrderDetail)
}

// GoodsSkus 普通商品 SKU 档位列表（/goods/normal/skus）。
func (e *Core) GoodsSkus(reqJSON string) string {
	return e.simpleDevice(reqJSON, trade.PathGoodsSkus)
}
