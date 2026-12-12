package flow

import (
	"context"
	"net/url"
	"strings"

	sdkdevice "github.com/xingchentye/PangGuaiReCore/internal/device"
	"github.com/xingchentye/PangGuaiReCore/internal/promo"
	"github.com/xingchentye/PangGuaiReCore/internal/protocol"
	"github.com/xingchentye/PangGuaiReCore/internal/service/device"
	"github.com/xingchentye/PangGuaiReCore/internal/service/welfare"
	"github.com/xingchentye/PangGuaiReCore/internal/trade"
)

// noFreeQuotaMsg 是「无足额免费额度或抵扣券」的中性提示（不含任何广告/视频文案）。
const noFreeQuotaMsg = "暂无可用免费额度或抵扣券"

// FreeUnlockResult 是免费出水成功的结果。
type FreeUnlockResult struct {
	Unlock             any              `json:"unlock"`
	Amount             float64          `json:"amount"`
	FinalAmount        float64          `json:"finalAmount"`
	MarketingDiscount  float64          `json:"marketingDiscount"`
	MarketingTypes     []int            `json:"marketingTypes,omitempty"`
	Marketing          []map[string]any `json:"marketing"`
	Promotions         string           `json:"promotions"`
	CouponsUnavailable bool             `json:"couponsUnavailable,omitempty"`
	Sync               any              `json:"sync,omitempty"`
	End                any              `json:"end,omitempty"`
}

// FreeUnlockFlow 免费出水决策流程： a) 查 cashierMarketing。
func (f *Flows) FreeUnlockFlow(ctx context.Context, req map[string]any) (*FreeUnlockResult, error) {
	dev := device.New(f.C)
	wf := welfare.New(f.C)

	if err := f.C.Home(ctx); err != nil {
		return nil, err
	}

	goodsID := toString(req["goodsId"])
	if goodsID == "" {
		goodsID = f.C.Goods().GoodsID
	}
	if goodsID != "" {
		if _, err := dev.GoodsDetail(ctx, protocol.GoodsDetailReq{GoodsID: goodsID}); err != nil {
			return nil, err
		}
	}
	gc := f.C.Goods()

	orgID := firstNonEmptyStr(toString(req["orgId"]), gc.OrgID)
	categoryCode := firstNonEmptyStr(toString(req["categoryCode"]), gc.CategoryCode)
	shopIDForCoupon := firstNonEmptyStr(orgID, gc.ShopID)

	useIntegral := boolVal(req["useIntegral"])
	waterVip := boolVal(req["waterVip"])

	// a) 收银营销（仅免费饮水 type==3001 抵扣）。
	var marketingDiscount float64
	var marketingItems []map[string]any
	var marketingTypes []int
	if boolVal(req["useMarketing"]) || req["useMarketing"] == nil {
		md, merr := wf.CashierMarketing(ctx, protocol.CashierMarketingReq{
			GoodsID:       goodsID,
			ShopID:        shopIDForCoupon,
			GoodsCategory: promo.CategoryCodeWater,
		})
		if merr == nil {
			beans := promo.ParseCashierMarketing(md)
			marketingDiscount, marketingItems, marketingTypes = analyzeMarketing(beans)
		}
	}

	// b) 可用券：参数缺失或请求失败则跳过并记 couponsUnavailable（不阻断主流程）。
	used := make([]trade.Promotion, 0)
	var couponDiscount float64
	couponsUnavailable := false
	cdata, cerr := wf.UsableCoupons(ctx, protocol.UsableCouponsReq{
		ShopID:       shopIDForCoupon,
		CategoryCode: categoryCode,
		GoodsID:      goodsID,
	})
	if cerr != nil {
		// 参数缺失或请求失败：跳过券抵扣（不阻断主流程），并标记 couponsUnavailable。
		couponsUnavailable = true
	} else {
		for _, p := range trade.ParsePromotions(cdata) {
			if trade.IsCouponUsable(p) {
				used = append(used, p)
				couponDiscount += promo.CouponPreferential(p.Raw)
			}
		}
	}

	// c) 组装 promotions（沿用既有逻辑）。
	promoJSON := trade.BuildPromotions(used, useIntegral, waterVip)

	skuID := toString(req["skuId"])
	extra := url.Values{}
	for _, k := range []string{"marketingList", "marketingId", "preferentialAmount"} {
		if v, ok := req[k]; ok {
			if s := toString(v); s != "" {
				extra.Set(k, s)
			}
		}
	}
	ures := protocol.WaterUnlockReq{
		SkuID:      skuID,
		Promotions: promoJSON,
		Shower:     sdkdevice.IsShower(req),
		Extra:      extra,
	}
	unlockPath := ures.Path()

	// 限流/退避守卫：下单类路径，按 goodsId 作为 key。
	if ok, wait := f.C.CheckGuard(unlockPath, goodsID); !ok {
		return nil, &RateLimited{RetryAfterMs: wait.Milliseconds()}
	}

	// e) 下单解锁。
	udata, err := dev.Unlock(ctx, ures)
	if err != nil {
		if strings.Contains(err.Error(), protocol.MsgRateLimited) {
			f.C.NoteRateLimited(unlockPath, goodsID)
			_, wait := f.C.CheckGuard(unlockPath, goodsID)
			return nil, &RateLimited{RetryAfterMs: wait.Milliseconds()}
		}
		// unlock 返回 code=-1（下单异常）→ 按既有映射归入「无足额免费额度」。
		if strings.Contains(err.Error(), "code=-1") {
			return nil, &NeedAdOrCoupon{
				Msg:  noFreeQuotaMsg,
				Data: buildNoFreeQuotaData(0, 0, marketingDiscount, marketingTypes, marketingItems, couponsUnavailable),
			}
		}
		return nil, err
	}

	amount := amountFromData(udata)
	finalAmount := amount - marketingDiscount - couponDiscount
	if finalAmount < 0 {
		finalAmount = 0
	}

	if finalAmount > 0 {
		return nil, &NeedAdOrCoupon{
			Msg:  noFreeQuotaMsg,
			Data: buildNoFreeQuotaData(amount, finalAmount, marketingDiscount, marketingTypes, marketingItems, couponsUnavailable),
		}
	}

	result := &FreeUnlockResult{
		Unlock:             udata,
		Amount:             amount,
		FinalAmount:        finalAmount,
		MarketingDiscount:  marketingDiscount,
		MarketingTypes:     marketingTypes,
		Marketing:          marketingItems,
		Promotions:         promoJSON,
		CouponsUnavailable: couponsUnavailable,
	}
	if boolVal(req["autoEnd"]) && skuID != "" && goodsID != "" {
		if syncData, serr := dev.WaterSync(ctx, protocol.WaterSyncReq{SkuID: skuID}); serr == nil {
			result.Sync = syncData
		}
		if endData, eerr := dev.WaterEnd(ctx, protocol.WaterEndReq{GoodsID: goodsID}); eerr == nil {
			result.End = endData
		}
	}
	return result, nil
}

// buildNoFreeQuotaData 组装「无足额免费额度/抵扣券」的 data。
func buildNoFreeQuotaData(amount, finalAmount, marketingDiscount float64, marketingTypes []int, marketing []map[string]any, couponsUnavailable bool) map[string]any {
	if marketingTypes == nil {
		marketingTypes = []int{}
	}
	if marketing == nil {
		marketing = []map[string]any{}
	}
	return map[string]any{
		"amount":             amount,
		"finalAmount":        finalAmount,
		"marketingTypes":     marketingTypes,
		"marketingDiscount":  marketingDiscount,
		"marketing":          marketing,
		"couponsUnavailable": couponsUnavailable,
	}
}

// amountFromData 从解锁/结算 data 中读取金额（float64，缺失按 0）。
func amountFromData(data any) float64 {
	m, ok := data.(map[string]any)
	if !ok {
		return 0
	}
	for _, k := range []string{"amount", "payAmount", "needPayAmount", "realAmount", "payPrice"} {
		if v, ok := m[k]; ok {
			return floatVal(v)
		}
	}
	return 0
}

// analyzeMarketing 汇总收银营销： - marketingDiscount：仅 typ。
func analyzeMarketing(items []promo.CashierMarketingBean) (float64, []map[string]any, []int) {
	var total float64
	sel := make([]map[string]any, 0, len(items))
	types := make([]int, 0, len(items))
	seen := map[int]bool{}
	for _, it := range items {
		if it.Type != 0 && !seen[it.Type] {
			seen[it.Type] = true
			types = append(types, it.Type)
		}
		p := floatVal(it.PreferentialAmount)
		if it.Type == promo.MarketingTypeFreeWater && p > 0 {
			total += p
		}
		if it.Type == promo.MarketingTypeVideo || p <= 0 {
			continue
		}
		sel = append(sel, map[string]any{
			"type":               it.Type,
			"marketingName":      toString(it.Raw["marketingName"]),
			"preferentialAmount": it.PreferentialAmount,
		})
	}
	return total, sel, types
}
