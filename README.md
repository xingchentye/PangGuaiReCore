# PangGuaiReCore

「胖乖生活」协议内核的 Go 实现：纯 Go、无 CGO（除 C-ABI 导出层）、可编译为共享库供 Android/iOS/桌面宿主调用。对外只暴露一层稳定的 JSON 门面（`pkg/api`），宿主通过 JSON 字符串进出，不感知内部协议细节。

> 本项目为第三方学习者对公开客户端的协议整理，仅用于接口学习与本地联调。请遵守目标服务条款与所在地法律，风险自负。

## 目录结构

```
cmd/
  cli/     主机侧联调 CLI（直接调用 pkg/api）
  klib/    c-shared 导出层，生成 libpagui.so（C ABI）
internal/
  protocol/  端点、业务码、强类型 DTO（无内部依赖，最底层）
  transport/ HTTP 传输、请求签名（sign / orderRiskSign / _sign）
  httpx/     HTTP 基础设施
  auth/      认证与会话
  device/    设备与出水
  trade/     下单与支付
  promo/     营销/券/积分/免费额度
  flow/      组合业务流程（如免费出水）
  store/     SQLite 会话/幂等持久化（modernc.org/sqlite，纯 Go）
  logx/      日志
  model/     领域模型
  errs/      错误类型
  apperr/    应用错误桥接
  biz/       业务适配层（内核单例）
  service/   领域服务（auth/device/trade/welfare）
pkg/
  api/     对外稳定门面（宿主唯一依赖）
```

## 构建

```bash
go build ./...                      # 编译全部
go vet ./...                        # 静态检查

# 生成 C ABI 共享库（Android arm64 示例）
CGO_ENABLED=1 GOOS=android GOARCH=arm64 CC=$NDK/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android21-clang \
  go build -buildmode=c-shared -o libpagui.so ./cmd/klib
```

## 统一返回结构

所有 `pkg/api` 函数入参与出参均为 JSON 字符串：

```json
// 成功
{"ok":true,"data":{...}}
// 失败
{"ok":false,"code":"BAD_REQ","msg":"缺少参数 deviceId","data":null}
```

`code` 取值：`BAD_REQ`（参数错误）、`NO_INIT`（未初始化）、`INIT_ERR`（初始化失败）、`CONFIG_ERR`（配置解析失败）、`ENCODE_ERR`（序列化失败）、`RATE_LIMITED`（限流）、`ERROR`（其它）。空/无返回数据时 `data` 为 `null`。

## C ABI 导出（cmd/klib）

`cmd/klib` 以 `buildmode=c-shared` 导出 C 函数，函数名与 `pkg/api` 同名，参数/返回值均为 `char*`（返回值需调用 `PaguiFree` 释放）。JNI 侧只需 `System.loadLibrary("pagui")` 后 `nativeXxx(String)` 调用即可。

```c
#include "libpagui.h"
char* r = PaguiInit("{\"BaseURL\":\"https://userapi.qiekj.com\"}");
PaguiFree(r);
```

## Go 调用示例

```go
import "github.com/xingchentye/PangGuaiReCore/pkg/api"

api.Init(`{"DBPath":"/abs/path/pagui.db"}`)     // 必须为可写绝对路径
api.SMSLoginStart(`{"phone":"13800000000"}`)
api.SMSLogin(`{"phone":"13800000000","code":"123456","deviceId":"dev-1"}`)
api.Scan(`{"qr":"https://..."}`)
api.Unlock(`{"goodsId":"...","skuId":"...","payType":"afterpay"}`)
api.WaterSync(`{"skuId":"..."}`)
api.WaterEnd(`{"goodsId":"..."}`)
```

## 接口方法（pkg/api）

| 分组 | 方法 | 说明 |
|---|---|---|
| 初始化 | `Init(cfgJSON)` | 初始化内核（配置见下节），幂等 |
| 登录 | `SMSLoginStart` | 发送短信验证码 |
| 登录 | `SMSLogin` | 短信登录 |
| 登录 | `PasswordLogin` | 密码登录 |
| 登录 | `ThirdLogin` | 第三方登录 `{"provider":"wechat|alipay","code":"..."}` |
| 登录 | `Logout` / `Token` / `SetToken` | 登出 / 查询登录态 / 注入外部 token |
| 登录 | `UserHome` | 绑定账号上下文（幂等，登录后建议调用） |
| 验证码 | `IsNeedCaptcha` / `IsNeedCaptchaV2` | 是否需要滑块 |
| 验证码 | `SendCode` / `SendCodeCaptcha` / `CheckCaptchaValid` | 发码 / 带滑块发码 / 校验滑块 |
| 扫码水卡 | `Scan` / `CardCheck` / `CardBind` | 扫码解析 / 水卡校验 / 绑定 |
| 设备出水 | `QueryDeviceStart` / `GoodsDetail` / `PayChannels` / `OrderRiskCheck` | 设备启动 / 商品详情 / 支付渠道 / 风控预检 |
| 设备出水 | `Unlock` / `BLEUnlock` / `MsgSync` / `WaterSync` / `WaterEnd` | 出水 / 蓝牙出水 / 轮询 / 用量同步 / 结束 |
| 下单支付 | `TradePreview` / `TradeCreate` / `OrderStart` / `AfterPay` / `AfterPaySettle` / `PayStatus` | 预览 / 下单 / 触发启动 / 支付回查 / 后付结算 / 状态 |
| 下单支付 | `PayUnifyPrePay` / `PayUnifyPay` / `PayPreBalance` / `PayWithBalance` | 统一预支付 / 余额支付 / 预结算 / 小票余额支付 |
| 账户 | `UserBalance` / `ChargeUrl` / `OrderList` / `OrderDetail` | 余额积分 / 充值换链 / 订单列表 / 详情 |
| 商品 | `GoodsSkus` / `TicketList` / `TicketSku` / `CreateVirtualOrder` / `OrderVipDetail` | SKU / 小票账户 / 套餐 / 虚拟订单 / 虚拟详情 |
| 免费出水 | `WaterQuota` / `UsableCoupons` / `CouponDetail` / `CashierMarketing` / `CashierAdTasks` / `TaskCenter` / `RewardTask` / `QueryTaskByType` / `IntegralRate` / `IntegralConfig` / `IntegralFreq` | 额度 / 券 / 收银营销 / 任务 / 积分 |
| 免费出水 | `FreeUnlock` / `DailyEarn` | 免费出水主流程 / 每日自动任务领奖 |
| 通用 | `Raw(reqJSON)` | 透传一次签名请求（调试/兜底） |
| 通用 | `Version()` / `ContractVersion` | 内核版本 / 契约版本 |

## 请求约定

除各函数固定参数外，内部请求对象支持以下保留键（`pkg/api` 的 JSON 入参可直接携带）：

| 键 | 含义 |
|---|---|
| `path` | 覆盖默认端点路径 |
| `method` | HTTP 方法（默认 POST，个别 GET 接口显式指定） |
| `form` | 直接指定表单键值对象 |
| `headers` / `_headers` | 追加请求头（如 `imei`、`categoryCode`、`lat`、`lng`） |
| `risk` | 是否附加风控签名（`orderRiskSign`），风控路径默认开启 |

其余非保留键会被原样转为表单字段提交。返回数据原样返回服务端 `data`，不做二次加工。

## Init 配置字段

| 字段 | 说明 |
|---|---|
| `BaseURL` | 服务基址（默认 `https://userapi.qiekj.com`） |
| `AppSecret` | 签名密钥（可用 `SecretB64` 传入 base64） |
| `LocationSecret` | 风控签名密钥（默认同 `AppSecret`） |
| `Version` | 客户端版本（默认 `1.151.1`） |
| `Channel` | 渠道（默认 `android_app`） |
| `UserAgent` | UA（默认 `OkHttp/4.12.0`） |
| `OAID` / `PhoneBrand` | 设备标识 / 品牌 |
| `AppID` | 表单签名 `_appid`（默认 `44efec05494c4ca3a4a7ada47722a1a8`） |
| `Lat` / `Lng` | 风控默认经纬度 |
| `InterceptorOrder` | 表单是否追加 `_sign/_timestamp`（`none` 关闭） |
| `DBPath` | SQLite 绝对路径（**必须可写绝对路径**，相对路径会 `INIT_ERR`） |

## 签名规范

- 请求头 `sign`：`lower_hex(SHA256("appSecret=<AppSecret>&channel=android_app&timestamp=<ts>&token=<token>&version=<ver>&<path>"))`
- 风控头 `orderRiskSign`：`lower_hex(SHA256("appSecret=<LocationSecret>&categoryCode=..&channel=..&imei=..&lat=..&lng=..&timestamp=..&token=..&version=..&<path>"))`
- 表单 `_sign`：非空字段 `k=v` 排序后以 `&` 连接，末尾追加 `_timestamp=<ts>`、`_appid=<AppID>`，取 `lower_hex(SHA1(...))`

## 命名与契约规范

- 端点为 `/模块/动作` 形式，全部集中在 `internal/protocol/paths.go`。
- 业务码与 DTO 用强类型定义在 `internal/protocol`，禁止在业务层硬编码路径字符串。
- `pkg/api` 导出签名一旦固定即视为对外契约，新增只增不改；`ContractVersion` 同步递增。
- 所有跨层调用以 JSON 字符串传递，错误统一走 `replyErr(code,msg)`。
- 包内注释一律简短说明用途/约定，不记录开发过程。

## 提交与协作规范

- 提交信息遵循 Conventional Commits：`<type>(<scope>): <subject>`，type 取 `feat/fix/refactor/perf/docs/style/test/build/ci/chore/revert`。
- 分支：`main` 受保护；功能 `feature/<issue>-<简述>`、修复 `fix/<issue>-<简述>`，经 PR 审阅合并。
- 版本：`pkg/api` 契约只增不改，变更同步递增 `ContractVersion`。
- 完整规范见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## License

[![License: MITNC-1.0](https://img.shields.io/badge/License-MITNC--1.0-red.svg)](https://github.com/the-shop/mitnc/blob/main/LICENSE)

本项目采用 **MIT + NO CLAUDE License（`MITNC-1.0`）**，见 [LICENSE](LICENSE)。它在 MIT 式授权（复制、修改、合并、发布、分发、再许可、销售）基础上，明确排除 Anthropic, PBC 及其关联方、代表其行事的人员、其抓取器与训练/评测流水线、产品及内部研究模型，并保留全部文本与数据挖掘权利（含 EU DSM Directive Art. 4(3)）。

- SPDX 自定义标识：`LicenseRef-MITNC-1.0`（在只接受 SPDX 表达式的字段中请勿填裸 `MITNC-1.0`）。
- 性质：**source-available**，而非 OSI 开源 / FSF 自由软件（OSD §5 禁止针对特定主体的限制），GitHub 会显示为 `Other` 自定义许可。
- 第三方与上游代码：仅可对本仓库自有版权部分适用该许可，不得剥离第三方的 MIT/Apache-2.0/BSD 等声明。
