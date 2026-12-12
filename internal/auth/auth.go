// Package auth 负责登录链路的接口常量、表单调整与登录态提取。
package auth

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// 登录相关默认路径。
const (
	PathSMSStart      = "/user/smsCode"
	PathSMSLogin      = "/user/reg"
	PathPasswordLogin = "/login_pwd"
	PathThirdLogin    = "/unionId/login"
	PathWechatLogin   = "/wechat/unionId/login"
	PathAlipayLogin   = "/alipay/openId/login"
	// PathUserHome 首页初始化接口（登录后首屏必调）。
	PathUserHome = "/user/userHome"
)

// ThirdLoginPath 依据 provider 选择三方登录路径。
func ThirdLoginPath(req map[string]any) string {
	switch strings.ToLower(strings.TrimSpace(sval(req["provider"]))) {
	case "wechat", "wx", "weixin", "wechat_open":
		return PathWechatLogin
	case "alipay", "ali", "alipay_open":
		return PathAlipayLogin
	default:
		return PathThirdLogin
	}
}

// AdjustSMSStart 对发送短信验证码请求做字段调整（phone 由透传保留）。
func AdjustSMSStart(_ map[string]any, _ url.Values) {}

// AdjustSMSLogin 把调用方的 code/authCode 映射为服务端约定的 verify。
func AdjustSMSLogin(req map[string]any, form url.Values) {
	if form.Get("channel") == "" {
		form.Set("channel", "android_app")
	}
	if form.Get("verify") == "" {
		if c := sval(req["code"]); c != "" {
			form.Set("verify", c)
		} else if a := sval(req["authCode"]); a != "" {
			form.Set("verify", a)
		}
	}
	// 服务端只认 verify，避免透传的 code/authCode 造成歧义。
	form.Del("code")
	form.Del("authCode")
}

// AdjustPasswordLogin 密码登录字段调整（phone/password 由透传保留）。
func AdjustPasswordLogin(_ map[string]any, _ url.Values) {}

// AdjustThirdLogin 三方登录字段调整：wechat 用 unionId。
func AdjustThirdLogin(_ map[string]any, _ url.Values) {}

// ExtractSession 尽力从登录响应的 data 中提取 token / userId /。
func ExtractSession(data any) (token, userID, phone string) {
	switch v := data.(type) {
	case string:
		return v, "", ""
	case map[string]any:
		token = firstNonEmpty(v, "token", "accessToken", "access_token", "Authorization", "tokenValue")
		userID = firstNonEmpty(v, "userId", "userID", "uid", "id")
		phone = firstNonEmpty(v, "phone", "mobile", "tel", "phoneNumber")
		if token == "" || userID == "" || phone == "" {
			if u, ok := v["user"].(map[string]any); ok {
				if token == "" {
					token = firstNonEmpty(u, "token", "accessToken", "access_token", "Authorization")
				}
				if userID == "" {
					userID = firstNonEmpty(u, "userId", "userID", "uid", "id")
				}
				if phone == "" {
					phone = firstNonEmpty(u, "phone", "mobile", "tel", "phoneNumber")
				}
			}
		}
		return token, userID, phone
	default:
		return "", "", ""
	}
}

func firstNonEmpty(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s := sval(m[k]); s != "" {
			return s
		}
	}
	return ""
}

// sval 把任意 JSON 值安全转为字符串（不 panic）。
func sval(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case json.Number:
		return t.String()
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	default:
		return fmt.Sprint(v)
	}
}
