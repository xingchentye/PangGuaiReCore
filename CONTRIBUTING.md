# 贡献与提交规范

## 1. 提交信息（Conventional Commits）

格式：

```
<type>(<scope>): <subject>
```

- `type` 必填，取值：
  | type | 含义 |
  |---|---|
  | `feat` | 新功能 / 新接口 |
  | `fix` | 修复缺陷 |
  | `refactor` | 重构（不改行为） |
  | `perf` | 性能优化 |
  | `docs` | 文档 |
  | `style` | 格式（不影响逻辑） |
  | `test` | 测试 |
  | `build` | 构建 / 依赖 |
  | `ci` | CI 配置 |
  | `chore` | 杂项 |
  | `revert` | 回滚 |
- `scope` 选填，建议用包名或模块：`api` `transport` `auth` `device` `trade` `promo` `flow` `store` `biz` `protocol` `service` `build`。
- `subject` 用中文，祈使句、不加句号，≤ 50 字。
- 破坏性变更在 type 后加 `!`，并在正文写 `BREAKING CHANGE:` 说明。
- 正文说明「为什么改、影响面」，不要贴大段过程日志。

示例：

```
feat(api): 新增支付宝三方登录门面 ThirdLogin
fix(transport): 修正风控签名 orderRiskSign 的字段顺序
refactor(protocol): 端点常量收敛到 paths.go
docs(readme): 补充接口调用与提交规范
```

## 2. 分支规范

- `main` 为受保护主干，禁止直接推送，走 PR。
- 功能：`feature/<issue号>-<简述>`；修复：`fix/<issue号>-<简述>`。
- 提交前本地自检：`go build ./... && go vet ./... && gofmt -l .`。

## 3. Pull Request

- 标题同样遵循 Conventional Commits。
- 描述含：变更点、影响范围、验证方式（命令/结果）。
- 关联 issue：正文写 `Closes #<issue号>`。
- 至少 1 次独立审阅通过后合并；合并后删除源分支。

## 4. 版本与契约

- `pkg/api` 导出签名是对外契约，只增不改；变更需同步递增 `ContractVersion`。
- 发布打 tag：`vMAJOR.MINOR.PATCH`（语义化版本）。
