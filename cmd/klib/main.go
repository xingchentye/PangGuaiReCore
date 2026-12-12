// Package main 将 pkg/api 稳定门面导出为 C ABI 动态库（c-shared）。
package main

// #include <stdlib.h>
import "C"

import (
	"encoding/json"
	"unsafe"

	"github.com/xingchentye/PangGuaiReCore/pkg/api"
)

// goStr 负责 C 字符串 → Go 字符串，NULL 保护。
func goStr(c *C.char) string {
	if c == nil {
		return ""
	}
	return C.GoString(c)
}

// ret 负责 Go 字符串 → C 字符串（需由调用方通过 PaguiFree 释放）。
func ret(s string) *C.char {
	return C.CString(s)
}

func main() {}

// 初始化。

//export PaguiInit
func PaguiInit(c *C.char) *C.char { return ret(api.Init(goStr(c))) }

// 登录。

//export PaguiSMSLoginStart
func PaguiSMSLoginStart(c *C.char) *C.char { return ret(api.SMSLoginStart(goStr(c))) }

//export PaguiSMSLogin
func PaguiSMSLogin(c *C.char) *C.char { return ret(api.SMSLogin(goStr(c))) }

//export PaguiPasswordLogin
func PaguiPasswordLogin(c *C.char) *C.char { return ret(api.PasswordLogin(goStr(c))) }

//export PaguiThirdLogin
func PaguiThirdLogin(c *C.char) *C.char { return ret(api.ThirdLogin(goStr(c))) }

//export PaguiLogout
func PaguiLogout(c *C.char) *C.char { return ret(api.Logout(goStr(c))) }

// Token 无入参（api.Token() 无参数），返回当前登录态摘要 JSON。
func PaguiToken() *C.char { return ret(api.Token()) }

// PaguiSetToken 注入外部已登录 token（入参 JSON {"token":"..."}）。
func PaguiSetToken(s *C.char) *C.char { return ret(api.SetToken(goStr(s))) }

// UserHome 显式调用 /user/userHome 绑定账号上下文（幂等）。
func PaguiUserHome(c *C.char) *C.char { return ret(api.UserHome(goStr(c))) }

// 短信登录前置：阿里云滑块验证码。

//export PaguiIsNeedCaptcha
func PaguiIsNeedCaptcha(phone *C.char) *C.char {
	b, _ := json.Marshal(map[string]string{"phone": goStr(phone)})
	return ret(api.IsNeedCaptcha(string(b)))
}

//export PaguiCheckCaptchaValid
func PaguiCheckCaptchaValid(phone, param *C.char) *C.char {
	b, _ := json.Marshal(map[string]string{
		"phone":              goStr(phone),
		"captchaVerifyParam": goStr(param),
	})
	return ret(api.CheckCaptchaValid(string(b)))
}

//export PaguiSendCodeCaptcha
func PaguiSendCodeCaptcha(phone, param *C.char) *C.char {
	b, _ := json.Marshal(map[string]string{
		"phone":              goStr(phone),
		"captchaVerifyParam": goStr(param),
	})
	return ret(api.SendCodeCaptcha(string(b)))
}

// 扫码 / 水卡。

//export PaguiScan
func PaguiScan(c *C.char) *C.char { return ret(api.Scan(goStr(c))) }

//export PaguiCardCheck
func PaguiCardCheck(c *C.char) *C.char { return ret(api.CardCheck(goStr(c))) }

//export PaguiCardBind
func PaguiCardBind(c *C.char) *C.char { return ret(api.CardBind(goStr(c))) }

// 设备出水。

//export PaguiQueryDeviceStart
func PaguiQueryDeviceStart(c *C.char) *C.char { return ret(api.QueryDeviceStart(goStr(c))) }

//export PaguiGoodsDetail
func PaguiGoodsDetail(c *C.char) *C.char { return ret(api.GoodsDetail(goStr(c))) }

//export PaguiPayChannels
func PaguiPayChannels(c *C.char) *C.char { return ret(api.PayChannels(goStr(c))) }

//export PaguiOrderRiskCheck
func PaguiOrderRiskCheck(c *C.char) *C.char { return ret(api.OrderRiskCheck(goStr(c))) }

//export PaguiMsgSync
func PaguiMsgSync(c *C.char) *C.char { return ret(api.MsgSync(goStr(c))) }

//export PaguiUnlock
func PaguiUnlock(c *C.char) *C.char { return ret(api.Unlock(goStr(c))) }

//export PaguiBLEUnlock
func PaguiBLEUnlock(c *C.char) *C.char { return ret(api.BLEUnlock(goStr(c))) }

//export PaguiWaterSync
func PaguiWaterSync(c *C.char) *C.char { return ret(api.WaterSync(goStr(c))) }

//export PaguiWaterEnd
func PaguiWaterEnd(c *C.char) *C.char { return ret(api.WaterEnd(goStr(c))) }

// 下单 / 支付。

//export PaguiTradeCreate
func PaguiTradeCreate(c *C.char) *C.char { return ret(api.TradeCreate(goStr(c))) }

//export PaguiAfterPay
func PaguiAfterPay(c *C.char) *C.char { return ret(api.AfterPay(goStr(c))) }

//export PaguiAfterPaySettle
func PaguiAfterPaySettle(c *C.char) *C.char { return ret(api.AfterPaySettle(goStr(c))) }

//export PaguiPayStatus
func PaguiPayStatus(c *C.char) *C.char { return ret(api.PayStatus(goStr(c))) }

//export PaguiTradePreview
func PaguiTradePreview(c *C.char) *C.char { return ret(api.TradePreview(goStr(c))) }

//export PaguiOrderStart
func PaguiOrderStart(c *C.char) *C.char { return ret(api.OrderStart(goStr(c))) }

//export PaguiPayUnifyPrePay
func PaguiPayUnifyPrePay(c *C.char) *C.char { return ret(api.PayUnifyPrePay(goStr(c))) }

//export PaguiPayUnifyPay
func PaguiPayUnifyPay(c *C.char) *C.char { return ret(api.PayUnifyPay(goStr(c))) }

//export PaguiUserBalance
func PaguiUserBalance(c *C.char) *C.char { return ret(api.UserBalance(goStr(c))) }

//export PaguiChargeUrl
func PaguiChargeUrl(c *C.char) *C.char { return ret(api.ChargeUrl(goStr(c))) }

//export PaguiOrderList
func PaguiOrderList(c *C.char) *C.char { return ret(api.OrderList(goStr(c))) }

//export PaguiOrderDetail
func PaguiOrderDetail(c *C.char) *C.char { return ret(api.OrderDetail(goStr(c))) }

//export PaguiTicketList
func PaguiTicketList(c *C.char) *C.char { return ret(api.TicketList(goStr(c))) }

//export PaguiTicketSku
func PaguiTicketSku(c *C.char) *C.char { return ret(api.TicketSku(goStr(c))) }

//export PaguiCreateVirtualOrder
func PaguiCreateVirtualOrder(c *C.char) *C.char { return ret(api.CreateVirtualOrder(goStr(c))) }

//export PaguiPayPreBalance
func PaguiPayPreBalance(c *C.char) *C.char { return ret(api.PayPreBalance(goStr(c))) }

//export PaguiPayWithBalance
func PaguiPayWithBalance(c *C.char) *C.char { return ret(api.PayWithBalance(goStr(c))) }

//export PaguiOrderVipDetail
func PaguiOrderVipDetail(c *C.char) *C.char { return ret(api.OrderVipDetail(goStr(c))) }

// 看视频免费出水。

//export PaguiCashierMarketing
func PaguiCashierMarketing(c *C.char) *C.char { return ret(api.CashierMarketing(goStr(c))) }

//export PaguiCashierAdTasks
func PaguiCashierAdTasks(c *C.char) *C.char { return ret(api.CashierAdTasks(goStr(c))) }

//export PaguiTaskCenter
func PaguiTaskCenter(c *C.char) *C.char { return ret(api.TaskCenter(goStr(c))) }

//export PaguiRewardTask
func PaguiRewardTask(c *C.char) *C.char { return ret(api.RewardTask(goStr(c))) }

//export PaguiQueryTaskByType
func PaguiQueryTaskByType(c *C.char) *C.char { return ret(api.QueryTaskByType(goStr(c))) }

//export PaguiUsableCoupons
func PaguiUsableCoupons(c *C.char) *C.char { return ret(api.UsableCoupons(goStr(c))) }

//export PaguiCouponDetail
func PaguiCouponDetail(c *C.char) *C.char { return ret(api.CouponDetail(goStr(c))) }

//export PaguiWaterQuota
func PaguiWaterQuota(c *C.char) *C.char { return ret(api.WaterQuota(goStr(c))) }

//export PaguiIntegralRate
func PaguiIntegralRate(c *C.char) *C.char { return ret(api.IntegralRate(goStr(c))) }

//export PaguiIntegralConfig
func PaguiIntegralConfig(c *C.char) *C.char { return ret(api.IntegralConfig(goStr(c))) }

//export PaguiIntegralFreq
func PaguiIntegralFreq(c *C.char) *C.char { return ret(api.IntegralFreq(goStr(c))) }

//export PaguiFreeUnlock
func PaguiFreeUnlock(c *C.char) *C.char { return ret(api.FreeUnlock(goStr(c))) }

//export PaguiDailyEarn
func PaguiDailyEarn(c *C.char) *C.char { return ret(api.DailyEarn(goStr(c))) }

// 通用。

//export PaguiIsNeedCaptchaV2
func PaguiIsNeedCaptchaV2(phone *C.char) *C.char {
	b, _ := json.Marshal(map[string]string{"phone": goStr(phone)})
	return ret(api.IsNeedCaptchaV2(string(b)))
}

//export PaguiSendCode
func PaguiSendCode(phone *C.char) *C.char {
	b, _ := json.Marshal(map[string]string{"phone": goStr(phone)})
	return ret(api.SendCode(string(b)))
}

//export PaguiRaw
func PaguiRaw(c *C.char) *C.char { return ret(api.Raw(goStr(c))) }

// Version 无入参（api.Version() 无参数）。
func PaguiGoodsSkus(c *C.char) *C.char { return ret(api.GoodsSkus(goStr(c))) }

//export PaguiVersion
func PaguiVersion() *C.char { return ret(api.Version()) }

// 内存释放。

//export PaguiFree
func PaguiFree(p *C.char) { C.free(unsafe.Pointer(p)) }
