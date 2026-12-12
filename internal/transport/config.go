package transport

import (
	"encoding/base64"
	"strings"
)

// DefaultSecretB64 是 HeadInterceptor.secret 的 base64。
const DefaultSecretB64 = "bkZVOXBiRzhZUW9BZTFrRmgrRTdleXJkbFNMZ2x3RUplQTB3d0hCMWo1bz0="

// DefaultAppID 是表单签名 getSign 中固定追加的 _appid 值。
const DefaultAppID = "44efec05494c4ca3a4a7ada47722a1a8"

// DefaultChannel 是 PgAdSdk.APP_CHANNEL 静态常量。
const DefaultChannel = "android_app"

// Config 汇总 HTTP 传输 + 签名层所需的全部可配置项。
type Config struct {
	BaseURL          string
	AppSecret        string
	LocationSecret   string
	AppID            string // 默认 "44efec05494c4ca3a4a7ada47722a1a8"。
	Version          string
	Channel          string // 默认 "android_app"。
	OAID             string
	PhoneBrand       string
	UserAgent        string
	HeaderVersionKey string // 版本名头名，默认 "Version"（真机抓包确认）
	HeaderSignKey    string // SHA256 签名头名，默认 "sign"（真机抓包确认）
	// Lat / Lng 是风控头 orderRiskSign 所需的经纬度默认值。
	Lat string
	Lng string
	// InterceptorOrder 控制表单 body 是否追加 _sign/_timestamp。
	InterceptorOrder string
}

// SecretFromB64 将 base64(StdEncoding) 解码为字符串。
func SecretFromB64(b64 string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// NewDefaultConfig 返回带默认值的 Config。
func NewDefaultConfig() Config {
	secret, _ := SecretFromB64(DefaultSecretB64)
	return Config{
		BaseURL:          "https://userapi.qiekj.com",
		AppSecret:        secret,
		LocationSecret:   secret, // 已确认：LOCATION_SECRET 与 AppSecret 相同。
		AppID:            DefaultAppID,
		Version:          "1.151.1",
		Channel:          DefaultChannel,
		OAID:             "",
		PhoneBrand:       "",
		UserAgent:        defaultUserAgent("1.151.1"),
		HeaderVersionKey: "Version",
		HeaderSignKey:    "sign",
		InterceptorOrder: "none",
		Lat:              "39.903179", // 真机样例（Mi 10 / 2026-12-11 抓包）
		Lng:              "116.397755",
	}
}

// defaultUserAgent 按照 PROTOCOL 第2节的格式构造默认 UA。
func defaultUserAgent(version string) string {
	const pkg = "com.qiekj.user"
	const buildCode = "402"
	const androidRelease = "13"
	const okhttpVersion = "4.12.0"
	var b strings.Builder
	b.WriteString("QEUser/")
	b.WriteString(version)
	b.WriteString(" (")
	b.WriteString(pkg)
	b.WriteString("; build:")
	b.WriteString(buildCode)
	b.WriteString("; Android ")
	b.WriteString(androidRelease)
	b.WriteString("; userChannel:android_app; version:")
	b.WriteString(version)
	b.WriteString(") OkHttp/")
	b.WriteString(okhttpVersion)
	return b.String()
}
