// 本文档实现「看视频免费出水」的优惠（promotion）建模与解锁用 promotions 组装。
package trade

import (
	"encoding/json"
	"strconv"
	"strings"
)

// 促销类型常量（正数=实际启用，负数=未使用占位，15=水折扣 VIP）。
const (
	PromotionTypeMerchantCoupon    = "6"  // 商户券 实际启用。
	PromotionTypeMerchantCouponOff = "-6" // 商户券 未使用占位。
	PromotionTypePenguinCoupon     = "7"  // 企鹅券 实际启用。
	PromotionTypePenguinCouponOff  = "-7" // 企鹅券 未使用占位。
	PromotionTypeIntegral          = "8"  // 积分 实际启用。
	PromotionTypeIntegralOff       = "-8" // 积分 未使用占位。
	PromotionTypeWaterVip          = "15" // 水折扣 VIP。
)

// Promotion 是 activation/userVoucherCoupon 返回的可用券/资产。
type Promotion struct {
	AssetId        string         `json:"assetId"`
	PromotionId    string         `json:"promotionId"`
	PromotionType  string         `json:"promotionType"`
	OldPromotionId string         `json:"oldPromotionId"`
	OrgId          string         `json:"orgId"`
	Raw            map[string]any `json:"-"`
}

// OrderPromotion 是 goods/water/unlock 的 promotions 数。
type OrderPromotion struct {
	PromotionId    string `json:"promotionId"`
	PromotionType  string `json:"promotionType"`
	AssetId        string `json:"assetId"`
	OldPromotionId string `json:"oldPromotionId"`
	OrgId          string `json:"orgId"`
}

// ParsePromotions 把 userVoucherCoupon 的 data（数组）宽松解析。
func ParsePromotions(data any) []Promotion {
	arr, ok := data.([]any)
	if !ok {
		return nil
	}
	out := make([]Promotion, 0, len(arr))
	for _, it := range arr {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, Promotion{
			AssetId:        looseStr(m["assetId"]),
			PromotionId:    looseStr(m["promotionId"]),
			PromotionType:  looseStr(m["promotionType"]),
			OldPromotionId: looseStr(m["oldPromotionId"]),
			OrgId:          looseStr(m["orgId"]),
			Raw:            m,
		})
	}
	return out
}

// IsCouponUsable 判断某促销项是否为「覆盖水价、且可用」的券（promotionType）
func IsCouponUsable(p Promotion) bool {
	if p.PromotionType != PromotionTypeMerchantCoupon && p.PromotionType != PromotionTypePenguinCoupon {
		return false
	}
	for _, k := range []string{"isAvailable", "available"} {
		if v, ok := p.Raw[k]; ok {
			if b, isBool := v.(bool); isBool && !b {
				return false
			}
			if s, isStr := v.(string); isStr && strings.EqualFold(strings.TrimSpace(s), "false") {
				return false
			}
		}
	}
	return true
}

// BuildPromotions 复刻 App AfterPayUseAct.unLock 的 pro。
func BuildPromotions(usedCoupons []Promotion, useIntegral bool, waterVip bool) string {
	promos := make([]OrderPromotion, 0, len(usedCoupons)+3)
	if len(usedCoupons) == 0 {
		promos = append(promos, zeroPromo(PromotionTypeMerchantCouponOff, ""),
			zeroPromo(PromotionTypePenguinCouponOff, ""))
	} else {
		for _, c := range usedCoupons {
			promos = append(promos, OrderPromotion{
				PromotionId:    c.PromotionId,
				PromotionType:  c.PromotionType,
				AssetId:        c.AssetId,
				OldPromotionId: c.OldPromotionId,
				OrgId:          c.OrgId,
			})
		}
		switch usedCoupons[0].PromotionType {
		case PromotionTypeMerchantCoupon: // 首单是商户券 → 再补企鹅券占位。
			promos = append(promos, zeroPromo(PromotionTypePenguinCouponOff, ""))
		case PromotionTypePenguinCoupon: // 首单是企鹅券 → 再补商户券占位。
			promos = append(promos, zeroPromo(PromotionTypeMerchantCouponOff, ""))
		}
	}
	if useIntegral {
		promos = append(promos, zeroPromo(PromotionTypeIntegral, "0"))
	} else {
		promos = append(promos, zeroPromo(PromotionTypeIntegralOff, "0"))
	}
	if waterVip {
		promos = append(promos, zeroPromo(PromotionTypeWaterVip, "0"))
	}
	b, err := json.Marshal(promos)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// zeroPromo 生成一笔「零 id」促销项：promotionId/assetId/orgId。
func zeroPromo(promotionType, oldID string) OrderPromotion {
	return OrderPromotion{
		PromotionId:    "0",
		PromotionType:  promotionType,
		AssetId:        "0",
		OldPromotionId: oldID,
		OrgId:          "0",
	}
}

// looseStr 把任意 JSON 值安全转为字符串。
func looseStr(v any) string {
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
		b, err := json.Marshal(v)
		if err != nil {
			return ""
		}
		return string(b)
	}
}
