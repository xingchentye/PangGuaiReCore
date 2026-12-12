// Package trade 负责下单 / 支付参数 / 支付回查等交易侧接口的路径常量。
package trade

// 交易侧默认路径（由 biz 归一化为带前导 "/"）。
const (
	PathTradePreview       = "/trade/preview/v4"
	PathTradeCreate        = "/trade/create"
	PathOrderStart         = "/trade/order/start"
	PathPayUnifyPrePay     = "/pay/unify/prePay"
	PathPayUnifyPay        = "/pay/unify/pay"
	PathUserBalance        = "/user/balance"
	PathCommonChargeUrl    = "/common/charge/url"
	PathOrderList          = "/order/list"
	PathOrderDetail        = "/order/detail"
	PathTicketList         = "/tokenCoin/userTokenCoins"
	PathTicketSku          = "/tokenCoin/goods"
	PathCreateVirtualOrder = "/order/createVirtualOrder"
	PathPayPreBalance      = "/pay/preBalance"
	PathPayWithBalance     = "/pay/withBalance"
	PathOrderVipDetail     = "/order/vip/detail"
	// PathAfterPay 后付结算单创建（ApiService.afterPayCreate → @）
	PathAfterPay = "/order/afterPay/creating"
	// PathOrderPayStatus 支付/结算状态回查（ApiService.orderPaySt）
	PathOrderPayStatus = "/order/pay_status"
	// PathWsctradePayResultConfirm 支付结果确认。
	PathWsctradePayResultConfirm = "/wsctrade/order/pay-result-confirm"
)

// PathGoodsSkus 普通商品 SKU 档位列表。
const PathGoodsSkus = "/goods/normal/skus"
