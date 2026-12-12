// Package logx 是内核结构化日志层（默认基于 slog）。
package logx

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"
)

// Logger 是内核使用的最小日志接口。
type Logger interface {
	// Info 记录一次成功/普通事件。
	Info(ctx context.Context, msg string, kv ...any)
	// Warn 记录可恢复异常。
	Warn(ctx context.Context, msg string, kv ...any)
	// Error 记录失败事件。
	Error(ctx context.Context, msg string, kv ...any)
	// Enabled 表示是否启用。
	Enabled() bool
}

// Nop 是关闭状态的空实现。
type Nop struct{}

// Info 空实现。
func (Nop) Info(context.Context, string, ...any) {}

// Warn 空实现。
func (Nop) Warn(context.Context, string, ...any) {}

// Error 空实现。
func (Nop) Error(context.Context, string, ...any) {}

// Enabled 返回 false。
func (Nop) Enabled() bool { return false }

// slogLogger 是 Logger 的 slog 实现。
type slogLogger struct {
	l *slog.Logger
}

// New 构造一个基于 slog 的 Logger；enabled=false 时返回 Nop。
func New(enabled bool) Logger {
	if !enabled {
		return Nop{}
	}
	h := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})
	return &slogLogger{l: slog.New(h)}
}

// NewWithWriter 构造一个写往 w 的 Logger（便于测试）。
func NewWithWriter(w io.Writer, enabled bool) Logger {
	if !enabled {
		return Nop{}
	}
	h := slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo})
	return &slogLogger{l: slog.New(h)}
}

// Info 实现。
func (s *slogLogger) Info(ctx context.Context, msg string, kv ...any) {
	s.l.InfoContext(ctx, msg, Redact(kv)...)
}

// Warn 实现。
func (s *slogLogger) Warn(ctx context.Context, msg string, kv ...any) {
	s.l.WarnContext(ctx, msg, Redact(kv)...)
}

// Error 实现。
func (s *slogLogger) Error(ctx context.Context, msg string, kv ...any) {
	s.l.ErrorContext(ctx, msg, Redact(kv)...)
}

// Enabled 实现。
func (s *slogLogger) Enabled() bool { return true }

// Touch 记录一次请求的耗时摘要（req_id / path / ok / ms）。
func Touch(ctx context.Context, l Logger, reqID, path string, ok bool, ms int64, kv ...any) {
	if l == nil || !l.Enabled() {
		return
	}
	args := append([]any{"req_id", reqID, "path", path, "ok", ok, "ms", ms}, kv...)
	if ok {
		l.Info(ctx, "request", args...)
	} else {
		l.Warn(ctx, "request", args...)
	}
}

// sensitiveKeys 是默认需要脱敏的字段名（小写包含匹配）。
var sensitiveKeys = []string{"token", "password", "passwd", "secret", "authorization", "cookie", "session", "phone", "mobile"}

// Redact 对 key/value 参数里命中敏感字段名的值做脱敏。
func Redact(kv []any) []any {
	if len(kv) == 0 {
		return kv
	}
	out := make([]any, len(kv))
	copy(out, kv)
	for i := 0; i+1 < len(out); i += 2 {
		k, ok := out[i].(string)
		if !ok {
			continue
		}
		lk := strings.ToLower(k)
		for _, s := range sensitiveKeys {
			if strings.Contains(lk, s) {
				out[i+1] = mask(out[i+1])
				break
			}
		}
	}
	return out
}

// mask 把值替换为脱敏占位。
func mask(v any) any {
	switch x := v.(type) {
	case string:
		if x == "" {
			return ""
		}
		if len(x) <= 8 {
			return "***"
		}
		return x[:4] + "***" + x[len(x)-2:]
	default:
		return "***"
	}
}

// Timestamp 便于调用方记录统一时间。
func Timestamp() time.Time { return time.Now() }
