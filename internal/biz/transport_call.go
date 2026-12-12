package biz

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/xingchentye/PangGuaiReCore/internal/auth"
	"github.com/xingchentye/PangGuaiReCore/internal/errs"
	"github.com/xingchentye/PangGuaiReCore/internal/transport"
)

// do 是统一的请求执行入口：组装透传 form、风控参数、token。
func (e *Core) do(req map[string]any, defPath string, wantRisk bool, adjust func(map[string]any, url.Values)) (any, *errs.Error) {
	path := defPath
	if p := toString(req["path"]); p != "" {
		path = p
	}
	path = normalizePath(path)

	method := http.MethodPost
	if m := toString(req["method"]); m != "" {
		method = strings.ToUpper(m)
	}

	form := buildForm(req)
	headers := parseHeaders(req)
	risk := wantRisk || boolVal(req["risk"]) || isRiskPath(path)

	if risk {
		for _, k := range []string{"categoryCode", "imei", "lat", "lng"} {
			if v, ok := req[k]; ok {
				if s := toString(v); s != "" {
					headers[k] = s
				}
				form.Del(k)
			}
		}
	}

	if adjust != nil {
		adjust(req, form)
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	return e.callCtx(ctx, method, path, form, headers, risk)
}

// callCtx 发送一次签名请求（经 httpx 重试/限流外壳）。
func (e *Core) callCtx(ctx context.Context, method, path string, form url.Values, headers map[string]string, risk bool) (any, *errs.Error) {
	e.mu.RLock()
	cli := e.cli
	hx := e.hx
	token := e.token
	ready := e.ready
	e.mu.RUnlock()
	if !ready || cli == nil {
		return nil, errs.Errf(errs.Unknown, "内核未初始化")
	}
	if headers == nil {
		headers = map[string]string{}
	}

	if token != "" && !noTokenPaths[path] && form != nil && form.Get("token") == "" {
		form.Set("token", token)
	}

	var rd *transport.RiskData
	if risk || isRiskPath(path) {
		rd = &transport.RiskData{
			CategoryCode: headers["categoryCode"],
			Imei:         headers["imei"],
			Lat:          headers["lat"],
			Lng:          headers["lng"],
		}
	}

	var (
		status  int
		body    []byte
		err     error
		respTok string
	)
	// 登录类接口的 token 可能由响应头（Authorization / token）下发。
	if isLoginPath(path) {
		var resp *http.Response
		resp, body, err = cli.Do(ctx, method, path, form, headers, rd)
		if resp != nil {
			status = resp.StatusCode
			respTok = firstHeader(resp.Header, "Authorization", "authorization", "token", "Token", "X-Token")
		}
	} else if hx != nil {
		status, body, err = hx.Do(ctx, method, path, form, headers, rd)
	} else {
		var resp *http.Response
		resp, body, err = cli.Do(ctx, method, path, form, headers, rd)
		if resp != nil {
			status = resp.StatusCode
		}
	}
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, errs.Wrap(errs.NetErr, fmt.Errorf("请求超时: %w", err))
		}
		return nil, errs.Wrap(errs.NetErr, err)
	}

	if status == http.StatusUnauthorized {
		e.clearToken()
		return nil, errs.Errf(errs.TokenExpired, "登录态失效(401)")
	}

	data, codeVal, msg, hasCode := parseBody(body)
	if status < 200 || status >= 300 {
		if hasCode && msg != "" {
			return nil, &errs.Error{Code: errs.BizErr, Msg: msg}
		}
		return nil, errs.Wrap(errs.BizErr, fmt.Errorf("HTTP %d: %s", status, strings.TrimSpace(string(body))))
	}
	if hasCode && !codeIsZero(codeVal) {
		return nil, &errs.Error{Code: errs.BizErr, Msg: fmt.Sprintf("业务错误(code=%v): %s", codeVal, msg)}
	}
	// 登录接口若响应头携带 token 而 body 未带，则在此补全会话。
	if respTok != "" && isLoginPath(path) {
		if tok, uid, phone := auth.ExtractSession(data); tok == "" {
			e.setToken(respTok, uid, phone)
		}
	}
	return data, nil
}

// loginPaths 登录类接口（token 可能经响应头下发）。
var loginPaths = map[string]bool{
	auth.PathSMSLogin:      true,
	auth.PathPasswordLogin: true,
	auth.PathThirdLogin:    true,
	auth.PathWechatLogin:   true,
	auth.PathAlipayLogin:   true,
}

func isLoginPath(p string) bool { return loginPaths[p] }

// firstHeader 返回第一个非空响应头值（名称大小写不敏感）。
func firstHeader(h http.Header, names ...string) string {
	for _, n := range names {
		if v := strings.TrimSpace(h.Get(n)); v != "" {
			return v
		}
	}
	return ""
}
