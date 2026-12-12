// Package transport 负责 HTTP 传输、请求签名与响应解析。
package transport

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// riskPaths 是追加风控头的三条路径（与 PROTOCOL 第2.1节一致）。
var riskPaths = map[string]bool{
	"/goods/water/unlock":  true,
	"/goods/shower/unlock": true,
	"/trade/create":        true,
}

// RiskData 是风控头所需参数。
type RiskData struct {
	CategoryCode string
	Imei         string
	Lat          string
	Lng          string
}

// Client 是胖乖生活 API 的传输 + 签名客户端。
type Client struct {
	cfg Config
	hc  *http.Client
}

// NewClient 构造客户端；hc 为 nil 时使用 http.DefaultClient。
func NewClient(cfg Config, hc *http.Client) *Client {
	if hc == nil {
		hc = http.DefaultClient
	}
	return &Client{cfg: cfg, hc: hc}
}

// Config 返回客户端当前配置副本。
func (c *Client) Config() Config { return c.cfg }

// orderedEncodedPairs 把 url.Values 转为有序的 [name,value] 列表。
func orderedEncodedPairs(form url.Values) [][2]string {
	keys := make([]string, 0, len(form))
	for k := range form {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([][2]string, 0, len(keys))
	for _, k := range keys {
		for _, v := range form[k] {
			pairs = append(pairs, [2]string{url.QueryEscape(k), url.QueryEscape(v)})
		}
	}
	return pairs
}

// encodePairs 直接拼接已编码的 name=value 为表单体。
func encodePairs(pairs [][2]string) string {
	parts := make([]string, len(pairs))
	for i, p := range pairs {
		parts[i] = p[0] + "=" + p[1]
	}
	return strings.Join(parts, "&")
}

// Prepared 是一次“已组装但未发送”的请求快照，供 dry-run 预览使用。
type Prepared struct {
	Method string
	URL    string
	Body   string
	Header http.Header
}

// build 组装 http.Request（不发送）。
func (c *Client) build(ctx context.Context, method, path string, form url.Values, extraHeaders map[string]string, risk *RiskData, ts string) (*http.Request, string, error) {
	token, formHasToken := c.tokenFrom(form, extraHeaders)

	if method == "" {
		method = http.MethodPost
	}

	var bodyStr string
	var pairs [][2]string
	if form != nil {
		// 1) form -> 有序编码对。
		pairs = orderedEncodedPairs(form)
		// 2) 依据 InterceptorOrder 处理 token 与 _sign。
		switch c.cfg.InterceptorOrder {
		case "sign_then_head":
			// 先算 _sign（不含 token），再追加 token
			sign := FormSign(pairs, ts)
			if token != "" && !formHasToken {
				pairs = append(pairs, [2]string{"token", url.QueryEscape(token)})
			}
			pairs = append(pairs, [2]string{"_timestamp", ts}, [2]string{"_sign", sign})
		case "head_then_sign":
			// 先追加 token 到 form，再算 _sign（_sign 覆盖 token，兼容/实验）
			if token != "" && !formHasToken {
				pairs = append(pairs, [2]string{"token", url.QueryEscape(token)})
			}
			sign := FormSign(pairs, ts)
			pairs = append(pairs, [2]string{"_timestamp", ts}, [2]string{"_sign", sign})
		default:
			// "none"：App 不签名 body（SignInterceptor 死代码）
			if token != "" && !formHasToken {
				pairs = append(pairs, [2]string{"token", url.QueryEscape(token)})
			}
		}
	}

	base := strings.TrimRight(c.cfg.BaseURL, "/")
	fullURL := base + path
	var bodyReader io.Reader
	if method == http.MethodGet {
		// GET：表单参数（含 token）拼到 URL query。
		if len(pairs) > 0 {
			fullURL = base + path + "?" + encodePairs(pairs)
		}
	} else if form != nil {
		bodyStr = encodePairs(pairs)
		bodyReader = strings.NewReader(bodyStr)
	}
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, "", err
	}

	// 3) 设置全部头部。
	req.Header.Set("Authorization", token) // 规格：无 token 时也设置（空串）
	req.Header.Set(c.cfg.HeaderVersionKey, c.cfg.Version)
	req.Header.Set("channel", c.cfg.Channel)
	req.Header.Set("phoneBrand", c.cfg.PhoneBrand)
	req.Header.Set("deviceId", c.cfg.OAID)
	req.Header.Set("timestamp", ts)
	req.Header.Set(c.cfg.HeaderSignKey, HeadSign(c.cfg, path, token, ts))
	ua := c.cfg.UserAgent
	if ua == "" {
		ua = defaultUserAgent(c.cfg.Version)
	}
	req.Header.Set("User-Agent", ua)
	if form != nil && method != http.MethodGet {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=UTF-8")
	}

	// 4) 风控头（仅 3 条路径）
	if riskPaths[path] {
		rd := RiskData{}
		if risk != nil {
			rd = *risk
		}
		// extraHeaders 中若带 categoryCode/imei/lat/lng 则一并回填。
		if extraHeaders != nil {
			if v, ok := extraHeaders["categoryCode"]; ok && v != "" {
				rd.CategoryCode = v
			}
			if v, ok := extraHeaders["imei"]; ok && v != "" {
				rd.Imei = v
			}
			if v, ok := extraHeaders["lat"]; ok && v != "" {
				rd.Lat = v
			}
			if v, ok := extraHeaders["lng"]; ok && v != "" {
				rd.Lng = v
			}
		}
		req.Header.Set("orderRiskSign", RiskSign(c.cfg, path, token, ts, rd.CategoryCode, rd.Imei, rd.Lat, rd.Lng))
		req.Header.Set("orderRiskTimestamp", ts)
	}

	// 5) 自定义额外头（覆盖标准头）
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}

	return req, bodyStr, nil
}

// Prepare 组装请求但不发送，返回 dry-run 预览（方法/URL/请求体/头）。
func (c *Client) Prepare(method, path string, form url.Values, extraHeaders map[string]string, risk *RiskData) (*Prepared, error) {
	if method == "" {
		method = http.MethodPost
	}
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	req, bodyStr, err := c.build(context.Background(), method, path, form, extraHeaders, risk, ts)
	if err != nil {
		return nil, err
	}
	return &Prepared{Method: req.Method, URL: req.URL.String(), Body: bodyStr, Header: req.Header.Clone()}, nil
}

// Do 组装并发送一次请求。
func (c *Client) Do(ctx context.Context, method, path string, form url.Values, extraHeaders map[string]string, risk *RiskData) (*http.Response, []byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	req, _, err := c.build(ctx, method, path, form, extraHeaders, risk, ts)
	if err != nil {
		return nil, nil, err
	}

	// 发送并读取响应。
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, nil, err
	}
	return resp, data, nil
}

// tokenFrom 解析 token：优先 form 的 token 字段。
func (c *Client) tokenFrom(form url.Values, extraHeaders map[string]string) (token string, formHasToken bool) {
	if form != nil {
		if v := form.Get("token"); v != "" {
			return v, true
		}
	}
	if extraHeaders != nil {
		if v := extraHeaders["token"]; v != "" {
			return v, false
		}
		if v := extraHeaders["Authorization"]; v != "" {
			return v, false
		}
	}
	return "", false
}
