package flow

import (
	"context"
	"strings"
	"time"

	"github.com/xingchentye/PangGuaiReCore/internal/promo"
	"github.com/xingchentye/PangGuaiReCore/internal/protocol"
	"github.com/xingchentye/PangGuaiReCore/internal/service/welfare"
)

// dailyEarnLastDateKey 是「每日自动领取」上次运行日期（Asia/Shanghai）
const dailyEarnLastDateKey = "daily_earn:last_date"

// EarnClaim 是一条成功领取的奖励记录（只针对服务端已判定 completed 的任务）。
type EarnClaim struct {
	TaskCode string `json:"taskCode"`
	Name     string `json:"name"`
	Reward   any    `json:"reward,omitempty"`
}

// EarnSkip 是一条被跳过的任务记录（附原因）。
type EarnSkip struct {
	TaskCode string `json:"taskCode"`
	Name     string `json:"name"`
	Reason   string `json:"reason"`
}

// EarnSummary 是 DailyEarn 的返回结果。
type EarnSummary struct {
	Date         string      `json:"date"`
	Ran          bool        `json:"ran"`
	Claimed      []EarnClaim `json:"claimed"`
	Skipped      []EarnSkip  `json:"skipped"`
	ClaimedCount int         `json:"claimedCount"`
	IntegralTips any         `json:"integralTips,omitempty"`
	SkippedAll   bool        `json:"skipped_all,omitempty"`
	Reason       string      `json:"reason,omitempty"`
}

// DailyEarnFlow 自动领取「服务端已判定完成（completedStatus>0）」的任务。
func (f *Flows) DailyEarnFlow(ctx context.Context, force bool) (*EarnSummary, error) {
	wf := welfare.New(f.C)
	repo := f.C.Repo()
	date := shanghaiToday()

	if !force {
		if v, ok, kerr := repo.GetKV(dailyEarnLastDateKey); kerr == nil && ok && v == date {
			return &EarnSummary{
				Date:       date,
				Ran:        false,
				Claimed:    []EarnClaim{},
				Skipped:    []EarnSkip{},
				SkippedAll: true,
				Reason:     "already_ran_today",
			}, nil
		}
	}

	if err := f.C.Home(ctx); err != nil {
		return nil, err
	}

	data, err := wf.TaskList(ctx, protocol.TaskListReq{})
	if err != nil {
		return nil, err
	}

	items := extractTaskItems(data)
	summary := &EarnSummary{
		Date:         date,
		Ran:          true,
		Claimed:      []EarnClaim{},
		Skipped:      []EarnSkip{},
		IntegralTips: extractIntegralTips(data),
	}

	for _, it := range items {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		taskCode := toString(m[promo.FieldTaskCode])
		name := taskTitle(m)

		// 视频/广告类任务整体跳过（不领取、不提示）。
		if isVideoTask(name) {
			summary.Skipped = append(summary.Skipped, EarnSkip{TaskCode: taskCode, Name: name, Reason: "video_task"})
			continue
		}

		// 未完成的任务跳过——绝不伪造完成。
		if int(floatVal(m["completedStatus"])) <= 0 {
			summary.Skipped = append(summary.Skipped, EarnSkip{TaskCode: taskCode, Name: name, Reason: "not_completed"})
			continue
		}

		if taskCode == "" {
			summary.Skipped = append(summary.Skipped, EarnSkip{TaskCode: taskCode, Name: name, Reason: "empty_task_code"})
			continue
		}

		// 已完成：直接领取奖励（不调 task/completed）。
		rdata, rerr := wf.RewardTask(ctx, protocol.TaskRewardReq{TaskCode: taskCode})
		if rerr != nil {
			summary.Skipped = append(summary.Skipped, EarnSkip{TaskCode: taskCode, Name: name, Reason: "reward_failed:" + rerr.Error()})
			continue
		}
		summary.Claimed = append(summary.Claimed, EarnClaim{
			TaskCode: taskCode,
			Name:     name,
			Reward:   rewardSummary(promo.ParseTaskRewards(rdata)),
		})
	}

	summary.ClaimedCount = len(summary.Claimed)
	_ = repo.SetKV(dailyEarnLastDateKey, date)
	return summary, nil
}

// rewardSummary 把 getTaskReward 的奖励明细转换为干净的展示结构。
func rewardSummary(rewards []promo.TaskReward) any {
	if len(rewards) == 0 {
		return "ok"
	}
	out := make([]map[string]any, 0, len(rewards))
	for _, rw := range rewards {
		out = append(out, map[string]any{
			"awardType":   rw.AwardType,
			"awardNumber": rw.AwardNumber,
			"awardAmount": rw.AwardAmount,
			"awardCode":   rw.AwardCode,
		})
	}
	return out
}

// isVideoTask 判断任务名是否「看视频 / 看广告」类。
func isVideoTask(name string) bool {
	return strings.Contains(name, "看视频") || strings.Contains(name, "看广告")
}

// shanghaiToday 返回 Asia/Shanghai 时区的当天日期（YYYY-MM-DD）。
func shanghaiToday() string {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	return time.Now().In(loc).Format("2006-01-02")
}

// taskTitle 宽松取任务中文名（兼容多种拼写）。
func taskTitle(m map[string]any) string {
	for _, k := range []string{"title", "taskTitle", "taskName", "name"} {
		if s := toString(m[k]); s != "" {
			return s
		}
	}
	return ""
}

// extractTaskItems 从 task/list 的 data 中取出任务数组（兼容 {"items":[...]}）。
func extractTaskItems(data any) []any {
	if m, ok := data.(map[string]any); ok {
		for _, k := range []string{"items", "rows", "list", "records", "taskList"} {
			if arr, ok := m[k].([]any); ok {
				return arr
			}
		}
		return nil
	}
	if arr, ok := data.([]any); ok {
		return arr
	}
	return nil
}

// extractIntegralTips 取出 integralTips 提示文案（缺失返回 nil）。
func extractIntegralTips(data any) any {
	if m, ok := data.(map[string]any); ok {
		for _, k := range []string{"integralTips", "integralTip", "tips", "integralTipText"} {
			if v, ok := m[k]; ok {
				if s := toString(v); s != "" {
					return v
				}
			}
		}
	}
	return nil
}
