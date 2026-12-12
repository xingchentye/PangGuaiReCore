// Package device 负责扫码 / 水卡 / 设备启动 / 出水 / 用量同步 / 结束用水。
package device

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// 设备侧默认路径（由 biz 归一化为带前导 "/"）。
const (
	PathScan            = "/goods/scan/v2"
	PathGoodsDetails    = "/goods/normal/details"      // 商品/设备详情（取 imei/machineId/shopId/orgId）
	PathPayChannelAfter = "/payChannelRoute/afterPay"  // 后付可用支付渠道。
	PathOrderRiskCheck  = "/orderRisk/isCheckLocation" // 风控位置预检。
	PathCardCheck       = "/cloud/card/check"
	PathCardBind        = "/cloud/card/bind"
	PathDeviceStart     = "/machine/device_is_start"
	PathWaterUnlock     = "/goods/water/unlock"
	PathShowerUnlock    = "/goods/shower/unlock"
	PathBLEWaterUnlock  = "/goods/ble/water/unlock"
	PathBLEShowerUnlock = "/goods/ble/shower/unlock"
	PathMsgSync         = "/machine/msg/sync" // 出水解锁结果轮询（注意是 machine，不是 goods）
	PathWaterSync       = "/goods/water/sync"
	PathWaterEnd        = "/goods/endWater"
)

// DefaultPromotions 是出水解锁 /goods/water/unlock 的默认 promotions。
const DefaultPromotions = `[{"assetId":"0","oldPromotionId":"","orgId":"0","promotionId":"0","promotionType":"-6"},{"assetId":"0","oldPromotionId":"","orgId":"0","promotionId":"0","promotionType":"-7"},{"assetId":"0","oldPromotionId":"","orgId":"0","promotionId":"0","promotionType":"-8"}]`

// IsShower 判断本次出水是否走淋浴（shower=true 或 target/type 命中）。
func IsShower(req map[string]any) bool {
	if b, ok := req["shower"].(bool); ok && b {
		return true
	}
	for _, k := range []string{"target", "type", "deviceType", "mode", "goodsType"} {
		if strings.EqualFold(strings.TrimSpace(sval(req[k])), "shower") ||
			sval(req[k]) == "淋浴" {
			return true
		}
	}
	return false
}

// AdjustScan 归一化扫码请求体字段。
func AdjustScan(req map[string]any, form url.Values) {
	// 1) 显式动态键值（最高优先）
	if k := sval(req["fieldKey"]); k != "" {
		form.Set(k, sval(req["fieldValue"]))
		form.Del("fieldKey")
		form.Del("fieldValue")
		return
	}
	// 2) 归一化为真机 SN 字段。
	for _, alias := range []string{"SN", "qr", "qrCode", "scanCode", "sn"} {
		if v := sval(req[alias]); v != "" {
			for _, a := range []string{"SN", "qr", "qrCode", "scanCode", "sn"} {
				form.Del(a)
			}
			form.Set("SN", v)
			return
		}
	}
}

// AdjustUnlock 归一化出水解锁 body 为真机实证的 `skuId` + `promot。
func AdjustUnlock(req map[string]any, form url.Values) {
	sku := sval(req["skuId"])
	if sku == "" {
		sku = form.Get("skuId")
	}
	promo := sval(req["promotions"])
	if promo == "" {
		promo = form.Get("promotions")
	}
	if promo == "" {
		promo = DefaultPromotions
	}
	// 清空为仅保留 skuId + promotions。
	for k := range form {
		delete(form, k)
	}
	if sku != "" {
		form.Set("skuId", sku)
	}
	form.Set("promotions", promo)
}

// AdjustNoop 供仅需透传、无需额外加工的接口复用。
func AdjustNoop(_ map[string]any, _ url.Values) {}

// sval 把任意 JSON 值安全转为字符串。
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
