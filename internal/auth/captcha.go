// Package auth —— 短信登录前置的阿里云滑块验证码协议加工。
package auth

import "net/url"

// 短信登录验证码相关默认路径。
const (
	// PathCaptchaIsNeed 旧版预检（data 恒为 {"needCaptcha":true}）。
	PathCaptchaIsNeed = "/captcha/isNeedCaptcha"
	// PathCaptchaIsNeedV2 新版预检（data 为布尔）。
	PathCaptchaIsNeedV2 = "/common/isNeedCaptcha"
	// PathCaptchaCheck 校验滑块验证码参数是否有效（返回 data.result 布尔）。
	PathCaptchaCheck = "/captcha/checkCaptchaValid"
	// PathSendCode 普通短信发码（公开，无 token；参数 phone + template）。
	PathSendCode = "/common/sms/sendCode"
	// PathSendCodeCaptcha 携带验证码参数发送短信验证码（公开，无 token）。
	PathSendCodeCaptcha = "/common/sms/sendCode/captcha"
)

// 短信登录（account authorization）固定业务参数。
const (
	// BizTypeAccountAuth 对应服务端 businessType。
	BizTypeAccountAuth = "ACCOUNT_AUTHORIZATION"
	// AuthClientTypeAndroid 对应服务端 authorizationClientTyp。
	AuthClientTypeAndroid = "401"
)

// applyAuthIdentity 为请求补齐 businessType / authorizati。
func applyAuthIdentity(form url.Values) {
	if form.Get("businessType") == "" {
		form.Set("businessType", BizTypeAccountAuth)
	}
	if form.Get("authorizationClientType") == "" {
		form.Set("authorizationClientType", AuthClientTypeAndroid)
	}
}

// AdjustIsNeedCaptcha 查询是否需要验证码：仅补固定业务参数，phone 透传。
func AdjustIsNeedCaptcha(_ map[string]any, form url.Values) { applyAuthIdentity(form) }

// AdjustIsNeedCaptchaV2 新版预检：参数与旧版一致（phone + busines）
func AdjustIsNeedCaptchaV2(_ map[string]any, form url.Values) { applyAuthIdentity(form) }

// AdjustSendCode 普通发码：服务端只认 phone + template（templat）
func AdjustSendCode(_ map[string]any, form url.Values) {
	if form.Get("template") == "" {
		form.Set("template", BizTypeAccountAuth)
	}
}

// AdjustCheckCaptchaValid 校验验证码参数：补固定业务参数。
func AdjustCheckCaptchaValid(_ map[string]any, form url.Values) { applyAuthIdentity(form) }

// AdjustSendCodeCaptcha 携带验证码参数发码：补固定业务参数。
func AdjustSendCodeCaptcha(_ map[string]any, form url.Values) { applyAuthIdentity(form) }

// needCaptchaKeys 服务端可能把布尔值放在这些键上。
var needCaptchaKeys = []string{"needCaptcha", "need_captcha", "isNeedCaptcha"}

// resultKeys 校验结果布尔可能出现的键。
var resultKeys = []string{"result", "valid", "success"}

// NeedCaptchaFromData 从 isNeedCaptcha 的 data 中解析是否需要。
func NeedCaptchaFromData(data any) bool {
	if m, ok := data.(map[string]any); ok {
		for _, k := range needCaptchaKeys {
			if v, ok := m[k]; ok {
				return truthy(v)
			}
		}
		return false
	}
	return truthy(data)
}

// ResultFromData 从 checkCaptchaValid 的 data 中解析 data。
func ResultFromData(data any) bool {
	if m, ok := data.(map[string]any); ok {
		for _, k := range resultKeys {
			if v, ok := m[k]; ok {
				return truthy(v)
			}
		}
		return false
	}
	return truthy(data)
}

// truthy 宽松把 JSON 值判为布尔（bool / "true"|"1" / 非零数）。
func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case string:
		return t == "true" || t == "1" || t == "TRUE" || t == "True"
	case int:
		return t != 0
	case int64:
		return t != 0
	case float64:
		return t != 0
	}
	// json.Number 等：用 sval 转字符串再判。
	s := sval(v)
	return s == "1" || s == "true"
}
