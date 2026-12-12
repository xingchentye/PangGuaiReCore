// Package api 是对外稳定门面（C/JNI 只依赖本包）。
package api

import "github.com/xingchentye/PangGuaiReCore/internal/biz"

// 初始化。

// Init 用配置 JSON 初始化内核（基址、AppSecret、LocationSecret、版本）
func Init(cfgJSON string) string { return biz.Engine.Init(cfgJSON) }

// 登录。

// SMSLoginStart 发送短信验证码。
func SMSLoginStart(reqJSON string) string { return biz.Engine.SMSLoginStart(reqJSON) }

// SMSLogin 短信登录（验证码由调用方从用户处回传）。
func SMSLogin(reqJSON string) string { return biz.Engine.SMSLogin(reqJSON) }

// PasswordLogin 密码登录。
func PasswordLogin(reqJSON string) string { return biz.Engine.PasswordLogin(reqJSON) }

// ThirdLogin 第三方登录。
func ThirdLogin(reqJSON string) string { return biz.Engine.ThirdLogin(reqJSON) }

// Logout 登出并清理本地会话。
func Logout(reqJSON string) string { return biz.Engine.Logout(reqJSON) }

// Token 返回当前登录态摘要。
func Token() string { return biz.Engine.Token("") }

// SetToken 注入外部已登录 token（免登录直接出水）。
func SetToken(token string) string { return biz.Engine.ImportToken(token) }

// UserHome 显式调用 /user/userHome 绑定账号上下文（幂等）。
func UserHome(reqJSON string) string { return biz.Engine.UserHome(reqJSON) }

// 短信登录前置：阿里云滑块验证码。

// IsNeedCaptcha 查询手机号是否需要滑块验证码。
func IsNeedCaptcha(reqJSON string) string { return biz.Engine.IsNeedCaptcha(reqJSON) }

// IsNeedCaptchaV2 新版预检（/common/isNeedCaptcha）。
func IsNeedCaptchaV2(reqJSON string) string { return biz.Engine.IsNeedCaptchaV2(reqJSON) }

// SendCode 普通短信发码（/common/sms/sendCode）。
func SendCode(reqJSON string) string { return biz.Engine.SendCode(reqJSON) }

// CheckCaptchaValid 校验滑块验证码参数是否有效。
func CheckCaptchaValid(reqJSON string) string { return biz.Engine.CheckCaptchaValid(reqJSON) }

// SendCodeCaptcha 携带滑块验证码参数发送短信验证码（公开，无 token）。
func SendCodeCaptcha(reqJSON string) string { return biz.Engine.SendCodeCaptcha(reqJSON) }

// 扫码 / 水卡。

// Scan 扫码解析。
func Scan(reqJSON string) string { return biz.Engine.Scan(reqJSON) }

// CardCheck 水卡校验。
func CardCheck(reqJSON string) string { return biz.Engine.CardCheck(reqJSON) }

// CardBind 水卡绑定。
func CardBind(reqJSON string) string { return biz.Engine.CardBind(reqJSON) }

// 设备出水。

// QueryDeviceStart 查询设备启动信息。
func QueryDeviceStart(reqJSON string) string { return biz.Engine.QueryDeviceStart(reqJSON) }

// GoodsDetail 商品/设备详情（/goods/normal/details）。
func GoodsDetail(reqJSON string) string { return biz.Engine.GoodsDetail(reqJSON) }

// PayChannels 后付可用支付渠道（/payChannelRoute/afterPay）。
func PayChannels(reqJSON string) string { return biz.Engine.PayChannels(reqJSON) }

// OrderRiskCheck 风控位置预检（/orderRisk/isCheckLocation）。
func OrderRiskCheck(reqJSON string) string { return biz.Engine.OrderRiskCheck(reqJSON) }

// MsgSync 出水解锁结果轮询（/machine/msg/sync）。
func MsgSync(reqJSON string) string { return biz.Engine.MsgSync(reqJSON) }

// Unlock 出水（水机 waterUnlock / 淋浴 showerUnlock 同构）。
func Unlock(reqJSON string) string { return biz.Engine.Unlock(reqJSON) }

// BLEUnlock 蓝牙出水。
func BLEUnlock(reqJSON string) string { return biz.Engine.BLEUnlock(reqJSON) }

// WaterSync 用量同步。
func WaterSync(reqJSON string) string { return biz.Engine.WaterSync(reqJSON) }

// WaterEnd 结束用水。
func WaterEnd(reqJSON string) string { return biz.Engine.WaterEnd(reqJSON) }

// 下单 / 支付。

// TradeCreate 生成订单并取支付参数（支付宝/微信）。
func TradeCreate(reqJSON string) string { return biz.Engine.TradeCreate(reqJSON) }

// AfterPay 支付结果回查。
func AfterPay(reqJSON string) string { return biz.Engine.AfterPay(reqJSON) }

// AfterPaySettle 后付结算：发起/获取后付结算单（/order/afterPay/cre）
func AfterPaySettle(reqJSON string) string { return biz.Engine.AfterPaySettle(reqJSON) }

// PayStatus 支付/结算状态回查（/order/pay_status）。
func PayStatus(reqJSON string) string { return biz.Engine.PayStatus(reqJSON) }

// TradePreview 价格预览（/trade/preview/v4）。
func TradePreview(reqJSON string) string { return biz.Engine.TradePreview(reqJSON) }

// OrderStart 前付费设备重发/触发启动（/trade/order/start）。
func OrderStart(reqJSON string) string { return biz.Engine.OrderStart(reqJSON) }

// PayUnifyPrePay 统一预支付（/pay/unify/prePay）。
func PayUnifyPrePay(reqJSON string) string { return biz.Engine.PayUnifyPrePay(reqJSON) }

// PayUnifyPay 钱包余额支付（/pay/unify/pay）。
func PayUnifyPay(reqJSON string) string { return biz.Engine.PayUnifyPay(reqJSON) }

// UserBalance 余额与积分查询（/user/balance）。
func UserBalance(reqJSON string) string { return biz.Engine.UserBalance(reqJSON) }

// ChargeUrl 充值 H5 换链（/common/charge/url）。
func ChargeUrl(reqJSON string) string { return biz.Engine.ChargeUrl(reqJSON) }

// OrderList 订单列表（/order/list）。
func OrderList(reqJSON string) string { return biz.Engine.OrderList(reqJSON) }

// OrderDetail 订单详情（/order/detail）。
func OrderDetail(reqJSON string) string { return biz.Engine.OrderDetail(reqJSON) }

// GoodsSkus 普通商品 SKU 档位列表（/goods/normal/skus）。
func GoodsSkus(reqJSON string) string { return biz.Engine.GoodsSkus(reqJSON) }

// TicketList 小票账户列表（/tokenCoin/userTokenCoins）。
func TicketList(reqJSON string) string { return biz.Engine.TicketList(reqJSON) }

// TicketSku 小票套餐（/tokenCoin/goods）。
func TicketSku(reqJSON string) string { return biz.Engine.TicketSku(reqJSON) }

// CreateVirtualOrder 创建小票充值虚拟订单（/order/createVirtual）
func CreateVirtualOrder(reqJSON string) string { return biz.Engine.CreateVirtualOrder(reqJSON) }

// PayPreBalance 支付预结算（/pay/preBalance）。
func PayPreBalance(reqJSON string) string { return biz.Engine.PayPreBalance(reqJSON) }

// PayWithBalance 小票/余额支付（/pay/withBalance）。
func PayWithBalance(reqJSON string) string { return biz.Engine.PayWithBalance(reqJSON) }

// OrderVipDetail 虚拟订单详情（/order/vip/detail）。
func OrderVipDetail(reqJSON string) string { return biz.Engine.OrderVipDetail(reqJSON) }

// 看视频免费出水。

// CashierMarketing 后付付款方式列表（cashierMarketing/queryCa）
func CashierMarketing(reqJSON string) string { return biz.Engine.CashierMarketing(reqJSON) }

// CashierAdTasks 收银台广告任务列表（task/list）。
func CashierAdTasks(reqJSON string) string { return biz.Engine.CashierAdTasks(reqJSON) }

// TaskCenter 只读任务映射（task/list）。
func TaskCenter(reqJSON string) string { return biz.Engine.TaskCenter(reqJSON) }

// RewardTask 领取任务奖励（task/getTaskReward）。
func RewardTask(reqJSON string) string { return biz.Engine.RewardTask(reqJSON) }

// QueryTaskByType 按 taskCode 查任务详情（task/queryByType）。
func QueryTaskByType(reqJSON string) string { return biz.Engine.QueryTaskByType(reqJSON) }

// UsableCoupons 用户可用券（activation/userVoucherCoupon）。
func UsableCoupons(reqJSON string) string { return biz.Engine.UsableCoupons(reqJSON) }

// CouponDetail 券详情（couponDetail）。
func CouponDetail(reqJSON string) string { return biz.Engine.CouponDetail(reqJSON) }

// WaterQuota 免费水额度判定（waterQuota/getActive）。
func WaterQuota(reqJSON string) string { return biz.Engine.WaterQuota(reqJSON) }

// IntegralRate 当日积分消耗比率（GET integralUmp/consumeInteg）
func IntegralRate(reqJSON string) string { return biz.Engine.IntegralRate(reqJSON) }

// IntegralConfig 积分配置（GET integralUmp/config，无参）。
func IntegralConfig(reqJSON string) string { return biz.Engine.IntegralConfig(reqJSON) }

// IntegralFreq 账号积分频次（GET integralUmp/integralFreqFo）
func IntegralFreq(reqJSON string) string { return biz.Engine.IntegralFreq(reqJSON) }

// FreeUnlock 免费出水主流程：取券→组装 promotions→解锁。
func FreeUnlock(reqJSON string) string { return biz.Engine.FreeUnlock(reqJSON) }

// DailyEarn 每日自动完成可自证的积分/券任务并领奖（广告及外部 App 类任务跳过）。
func DailyEarn(reqJSON string) string { return biz.Engine.DailyEarn(reqJSON) }

// 通用。

// Raw 透传一次签名请求（调试/兜底）。
func Raw(reqJSON string) string { return biz.Engine.Raw(reqJSON) }

// Version 返回内核版本。
func Version() string { return `{"ok":true,"data":{"version":"0.1.0"}}` }

// ContractVersion 标识对外契约版本（pkg/api 导出门面签名 + 统一 reply）
const ContractVersion = "1.5.0"
