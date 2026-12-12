// Package protocol 定义「胖乖生活」协议的纯类型与常量：端点路径、业务 code、强类型 DTO。
package protocol

// 认证 / 会话相关端点。
const (
	PathSMSStart        = "/user/smsCode"
	PathSMSLogin        = "/user/reg"
	PathPasswordLogin   = "/login_pwd"
	PathThirdLogin      = "/unionId/login"
	PathWechatLogin     = "/wechat/unionId/login"
	PathAlipayLogin     = "/alipay/openId/login"
	PathUserHome        = "/user/userHome"
	PathCaptchaIsNeed   = "/captcha/isNeedCaptcha"
	PathCaptchaCheck    = "/captcha/checkCaptchaValid"
	PathSendCodeCaptcha = "/common/sms/sendCode/captcha"
)

// 设备 / 出水相关端点。
const (
	PathScan            = "/goods/scan/v2"
	PathGoodsDetails    = "/goods/normal/details"
	PathPayChannelAfter = "/payChannelRoute/afterPay"
	PathOrderRiskCheck  = "/orderRisk/isCheckLocation"
	PathCardCheck       = "/cloud/card/check"
	PathCardBind        = "/cloud/card/bind"
	PathDeviceStart     = "/machine/device_is_start"
	PathWaterUnlock     = "/goods/water/unlock"
	PathShowerUnlock    = "/goods/shower/unlock"
	PathBLEWaterUnlock  = "/goods/ble/water/unlock"
	PathBLEShowerUnlock = "/goods/ble/shower/unlock"
	PathMsgSync         = "/machine/msg/sync"
	PathWaterSync       = "/goods/water/sync"
	PathWaterEnd        = "/goods/endWater"
)

// 交易相关端点。
const (
	PathTradePreview             = "/trade/preview/v4"
	PathTradeCreate              = "/trade/create"
	PathOrderStart               = "/trade/order/start"
	PathPayUnifyPrePay           = "/pay/unify/prePay"
	PathPayUnifyPay              = "/pay/unify/pay"
	PathUserBalance              = "/user/balance"
	PathCommonChargeUrl          = "/common/charge/url"
	PathOrderList                = "/order/list"
	PathOrderDetail              = "/order/detail"
	PathTicketList               = "/tokenCoin/userTokenCoins"
	PathTicketSku                = "/tokenCoin/goods"
	PathCreateVirtualOrder       = "/order/createVirtualOrder"
	PathPayPreBalance            = "/pay/preBalance"
	PathPayWithBalance           = "/pay/withBalance"
	PathOrderVipDetail           = "/order/vip/detail"
	PathAfterPay                 = "/order/afterPay/creating"
	PathOrderPayStatus           = "/order/pay_status"
	PathWsctradePayResultConfirm = "/wsctrade/order/pay-result-confirm"
)

// 权益 / 营销 / 福利相关端点。
const (
	PathCashierMarketing       = "/cashierMarketing/queryCashierMarketingList"
	PathTaskList               = "/task/list"
	PathTaskCompleted          = "/task/completed"
	PathTaskGetReward          = "/task/getTaskReward"
	PathTaskQueryByType        = "/task/queryByType"
	PathCouponDetail           = "/couponDetail"
	PathActivationUserVoucher  = "/activation/userVoucherCoupon"
	PathWaterQuotaActive       = "/waterQuota/getActive"
	PathIntegralConsumeRate    = "/integralUmp/consumeIntegralRateForDay"
	PathIntegralConfig         = "/integralUmp/config"
	PathIntegralFreqForAccount = "/integralUmp/integralFreqForAccount"
)

// RiskPaths 是需要额外风控签名（orderRiskSign / orderRiskTimes）
var RiskPaths = map[string]struct{}{
	PathWaterUnlock:  {},
	PathShowerUnlock: {},
	PathTradeCreate:  {},
}

// NoTokenPaths 是无需注入 token 的端点集合。
var NoTokenPaths = map[string]struct{}{
	PathSMSStart:        {},
	PathSMSLogin:        {},
	PathPasswordLogin:   {},
	PathThirdLogin:      {},
	PathWechatLogin:     {},
	PathAlipayLogin:     {},
	PathCaptchaIsNeed:   {},
	PathCaptchaCheck:    {},
	PathSendCodeCaptcha: {},
}

// PathGoodsSkus 普通商品（饮水机等）的 SKU 档位列表（/goods/normal/s）
const PathGoodsSkus = "/goods/normal/skus"
