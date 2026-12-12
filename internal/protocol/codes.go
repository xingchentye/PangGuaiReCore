package protocol

// 统一业务错误码。
const (
	CodeOK             = "OK"                // 成功。
	CodeNoInit         = "NO_INIT"           // 内核未初始化。
	CodeNetwork        = "NETWORK"           // 网络错误 / 超时。
	CodeUnauthorized   = "UNAUTHORIZED"      // 登录态失效，需要重新登录。
	CodeBusiness       = "BUSINESS"          // 服务端业务错误。
	CodeNeedAdOrCoupon = "NEED_AD_OR_COUPON" // 抵扣后金额仍大于 0，需看广告或券。
	CodeRateLimited    = "RATE_LIMITED"      // 频控 / 冷却中。
	CodeUnknown        = "UNKNOWN"           // 未知错误。
)

// 服务端业务 code 的常见取值（用于映射，不做严格枚举）。
const (
	ServerCodeSuccess    = 0
	ServerCodeSuccessAlt = 200
	ServerCodeNotLogin   = 2 // 服务端未登录。
)

// 频控相关的服务端提示文案。
const (
	MsgRateLimited = "下单异常，请稍后再试"
)

// MessageKeys 是业务错误码到面向 App 的 messageKey 的统一映射规则。
var messageKeys = map[string]string{
	CodeNoInit:         "kernel_init_required",
	CodeNetwork:        "network_error",
	CodeUnauthorized:   "login_required",
	CodeBusiness:       "biz_error",
	CodeNeedAdOrCoupon: "need_ad_or_coupon",
	CodeRateLimited:    "please_retry_later",
	CodeUnknown:        "unknown_error",
}

// MessageKeyFor 返回错误码对应的统一 messageKey（不存在时返回空串）。
func MessageKeyFor(code string) string {
	if k, ok := messageKeys[code]; ok {
		return k
	}
	return ""
}
