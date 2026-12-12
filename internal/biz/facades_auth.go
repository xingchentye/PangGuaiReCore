package biz

import (
	"github.com/xingchentye/PangGuaiReCore/internal/auth"
)

// SMSLoginStart 发送短信验证码。
func (e *Core) SMSLoginStart(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	data, cerr := e.do(req, auth.PathSMSStart, false, auth.AdjustSMSStart)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// IsNeedCaptcha 查询手机号当前是否需要阿里云滑块验证码。
func (e *Core) IsNeedCaptcha(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	data, cerr := e.do(req, auth.PathCaptchaIsNeed, false, auth.AdjustIsNeedCaptcha)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(map[string]any{"needCaptcha": auth.NeedCaptchaFromData(data)})
}

// IsNeedCaptchaV2 新版预检：/common/isNeedCaptcha。
func (e *Core) IsNeedCaptchaV2(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	data, cerr := e.do(req, auth.PathCaptchaIsNeedV2, false, auth.AdjustIsNeedCaptchaV2)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(map[string]any{"needCaptcha": auth.NeedCaptchaFromData(data)})
}

// SendCode 普通短信发码（无滑块路径）：/common/sms/sendCode。
func (e *Core) SendCode(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	data, cerr := e.do(req, auth.PathSendCode, false, auth.AdjustSendCode)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// CheckCaptchaValid 校验滑块验证码参数是否有效。
func (e *Core) CheckCaptchaValid(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	data, cerr := e.do(req, auth.PathCaptchaCheck, false, auth.AdjustCheckCaptchaValid)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(map[string]any{"result": auth.ResultFromData(data)})
}

// SendCodeCaptcha 携带滑块验证码参数发送短信验证码（公开接口，无 token）。
func (e *Core) SendCodeCaptcha(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	data, cerr := e.do(req, auth.PathSendCodeCaptcha, false, auth.AdjustSendCodeCaptcha)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// SMSLogin 短信验证码登录。
func (e *Core) SMSLogin(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	data, cerr := e.do(req, auth.PathSMSLogin, false, auth.AdjustSMSLogin)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	if tok, uid, phone := auth.ExtractSession(data); tok != "" {
		e.setToken(tok, uid, phone)
	}
	return replyOK(data)
}

// PasswordLogin 密码登录。
func (e *Core) PasswordLogin(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	data, cerr := e.do(req, auth.PathPasswordLogin, false, auth.AdjustPasswordLogin)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	if tok, uid, phone := auth.ExtractSession(data); tok != "" {
		e.setToken(tok, uid, phone)
	}
	return replyOK(data)
}

// ThirdLogin 第三方登录（wechat→unionId，alipay→openId）。
func (e *Core) ThirdLogin(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	data, cerr := e.do(req, auth.ThirdLoginPath(req), false, auth.AdjustThirdLogin)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	if tok, uid, phone := auth.ExtractSession(data); tok != "" {
		e.setToken(tok, uid, phone)
	}
	return replyOK(data)
}

// Logout 清除本地会话（可空请求）。
func (e *Core) Logout(_ string) string {
	if !e.isReady() {
		return replyNoInit()
	}
	e.clearToken()
	return replyOK(map[string]any{})
}

// Token 返回当前登录态摘要（token/phone/userId）。
func (e *Core) Token(_ string) string {
	if !e.isReady() {
		return replyNoInit()
	}
	e.mu.RLock()
	token := e.token
	st := e.st
	e.mu.RUnlock()

	var phone, userID string
	if token != "" && st != nil {
		if sess, err := st.GetSession(token); err == nil && sess != nil {
			phone = sess.Phone
			userID = sess.UserID
		}
	}
	return replyOK(map[string]any{
		"token":  token,
		"phone":  phone,
		"userId": userID,
	})
}
