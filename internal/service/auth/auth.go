// Package auth 提供认证/会话域的强类型服务：短信验证码、短信/密码/三方登录、userH。
package auth

import (
	"context"
	"net/http"
	"net/url"

	authpkg "github.com/xingchentye/PangGuaiReCore/internal/auth"
	"github.com/xingchentye/PangGuaiReCore/internal/protocol"
	"github.com/xingchentye/PangGuaiReCore/internal/service"
)

// Service 是认证域服务。
type Service struct{ c service.Client }

// New 构造认证域服务。
func New(c service.Client) *Service { return &Service{c: c} }

// Session 是登录成功后解析出的会话信息。
type Session struct {
	Token  string
	UserID string
	Phone  string
	Data   any
}

// SendSMS 发送短信验证码（/user/smsCode）。
func (s *Service) SendSMS(ctx context.Context, form url.Values) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathSMSStart, form, nil, false)
}

// SMSLogin 短信登录（/user/reg），返回解析出的会话。
func (s *Service) SMSLogin(ctx context.Context, req protocol.SMSLoginReq) (*Session, error) {
	form := req.ToForm()
	if form.Get("channel") == "" {
		form.Set("channel", "android_app")
	}
	data, err := s.c.DoJSON(ctx, http.MethodPost, protocol.PathSMSLogin, form, nil, false)
	if err != nil {
		return nil, err
	}
	return toSession(data), nil
}

// PasswordLogin 密码登录（/login_pwd）。
func (s *Service) PasswordLogin(ctx context.Context, req protocol.PasswordLoginReq) (*Session, error) {
	data, err := s.c.DoJSON(ctx, http.MethodPost, protocol.PathPasswordLogin, req.ToForm(), nil, false)
	if err != nil {
		return nil, err
	}
	return toSession(data), nil
}

// ThirdLogin 三方登录（微信/支付宝/unionId）。
func (s *Service) ThirdLogin(ctx context.Context, path string, form url.Values) (*Session, error) {
	if path == "" {
		path = protocol.PathThirdLogin
	}
	data, err := s.c.DoJSON(ctx, http.MethodPost, path, form, nil, false)
	if err != nil {
		return nil, err
	}
	return toSession(data), nil
}

// UserHome 用户首页（/user/userHome）。
func (s *Service) UserHome(ctx context.Context) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathUserHome, url.Values{}, nil, false)
}

// toSession 用 auth.ExtractSession 解析会话。
func toSession(data any) *Session {
	token, userID, phone := authpkg.ExtractSession(data)
	return &Session{Token: token, UserID: userID, Phone: phone, Data: data}
}
