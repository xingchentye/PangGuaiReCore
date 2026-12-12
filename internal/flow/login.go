package flow

import (
	"context"

	authsvc "github.com/xingchentye/PangGuaiReCore/internal/service/auth"
)

// LoginFlow 编排登录：执行登录 → 应用会话（换 token 复位）→ 先调 userHom。
func (f *Flows) LoginFlow(
	ctx context.Context,
	loginFn func(context.Context) (*authsvc.Session, error),
	apply func(*authsvc.Session),
) (*authsvc.Session, error) {
	sess, err := loginFn(ctx)
	if err != nil {
		return nil, err
	}
	if apply != nil {
		apply(sess)
	}
	// userHome 先调：登录成功后立即预热首页（失败不致命，交由后续调用按需重试）。
	_ = f.C.Home(ctx)
	return sess, nil
}
