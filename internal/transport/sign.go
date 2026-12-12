package transport

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strings"
	"unicode/utf8"
)

// HexSHA256Lower 返回 SHA-256 的小写十六进制串。
func HexSHA256Lower(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// HexSHA1Lower 返回 SHA-1 的小写十六进制串。
func HexSHA1Lower(b []byte) string {
	sum := sha1.Sum(b)
	return hex.EncodeToString(sum[:])
}

// HeadSign 计算请求头 sign：lower_hex(SHA256("appSecret=..&channel=android_app&timestamp=..&token=..&version=..&<path>"))。
func HeadSign(cfg Config, path, token, ts string) string {
	var b strings.Builder
	b.WriteString("appSecret=")
	b.WriteString(cfg.AppSecret)
	b.WriteString("&channel=android_app&timestamp=")
	b.WriteString(ts)
	b.WriteString("&token=")
	b.WriteString(token)
	b.WriteString("&version=")
	b.WriteString(cfg.Version)
	b.WriteString("&")
	b.WriteString(path)
	return HexSHA256Lower([]byte(b.String()))
}

// RiskSign 计算风控头 orderRiskSign：lower_hex(SHA256("appSecret=..&categoryCode=..&channel=..&imei=..&lat=..&lng=..&timestamp=..&token=..&version=..&<path>"))。
func RiskSign(cfg Config, path, token, ts, categoryCode, imei, lat, lng string) string {
	var b strings.Builder
	b.WriteString("appSecret=")
	b.WriteString(cfg.LocationSecret)
	b.WriteString("&categoryCode=")
	b.WriteString(categoryCode)
	b.WriteString("&channel=android_app&imei=")
	b.WriteString(imei)
	b.WriteString("&lat=")
	b.WriteString(lat)
	b.WriteString("&lng=")
	b.WriteString(lng)
	b.WriteString("&timestamp=")
	b.WriteString(ts)
	b.WriteString("&token=")
	b.WriteString(token)
	b.WriteString("&version=")
	b.WriteString(cfg.Version)
	b.WriteString("&")
	b.WriteString(path)
	return HexSHA256Lower([]byte(b.String()))
}

// SignFieldValue 近似 Java RegexUtil.hasSpecialCharact。
func SignFieldValue(rawEncodedValue string) string {
	if !hasSpecialCharacters(rawEncodedValue) {
		return rawEncodedValue
	}
	decoded, err := url.QueryUnescape(rawEncodedValue)
	if err != nil {
		return rawEncodedValue
	}
	return decoded
}

// hasSpecialCharacters 判断是否包含 '%'、'+' 或非 ASCII 字节。
func hasSpecialCharacters(s string) bool {
	if strings.ContainsAny(s, "%+") {
		return true
	}
	for _, r := range s {
		if r > 127 || r == utf8.RuneError {
			return true
		}
	}
	return false
}

// FormSign 计算表单签名 _sign：非空字段 k=v 排序后拼 & 并附 _timestamp、_appid，取小写 SHA1。
func FormSign(kv [][2]string, ts string) string {
	list := make([]string, 0, len(kv)+2)
	for _, pair := range kv {
		if pair[1] == "" {
			continue
		}
		list = append(list, pair[0]+"="+SignFieldValue(pair[1]))
	}
	list = append(list, "_timestamp="+ts)
	list = append(list, "_appid="+DefaultAppID)
	sort.Strings(list)
	return HexSHA1Lower([]byte(strings.Join(list, "&")))
}
