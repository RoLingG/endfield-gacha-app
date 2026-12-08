package retry

import (
	"context"
	"fmt"
	"time"
)

// Config 定义指数退避重试策略参数。
type Config struct {
	MaxAttempts  int           // 最大尝试次数（包含首次执行）
	InitialDelay time.Duration // 首次重试前的初始退避时长
	MaxDelay     time.Duration // 单次退避等待时长上限
	Multiplier   float64       // 每次退避等待时长的指数增长倍数
}

// DefaultConfig 为默认重试配置：最多尝试 3 次，初始退避 1 秒，按 2 倍递增，上限 10 秒。
var DefaultConfig = Config{
	MaxAttempts:  3,
	InitialDelay: 1 * time.Second,
	MaxDelay:     10 * time.Second,
	Multiplier:   2.0,
}

// Do 使用指定重试配置执行 fn，等价于传入 context.Background() 调用 DoWithContext。
func Do(fn func() error, cfg Config) error {
	return DoWithContext(context.Background(), fn, cfg)
}

// DoWithContext 使用指数退避策略重试执行 fn，直至成功、耗尽 MaxAttempts 或 ctx 被取消。
// 每次执行前与退避等待期间均响应 ctx 取消并立即返回包装后的上下文错误。
func DoWithContext(ctx context.Context, fn func() error, cfg Config) error {
	var lastErr error
	delay := cfg.InitialDelay
	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return fmt.Errorf("操作被取消: %w", ctx.Err())
		default:
		}
		lastErr = fn()
		if lastErr == nil {
			return nil
		}
		if attempt < cfg.MaxAttempts {
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return fmt.Errorf("重试等待期间被取消: %w", ctx.Err())
			}
			delay = time.Duration(float64(delay) * cfg.Multiplier)
			if delay > cfg.MaxDelay {
				delay = cfg.MaxDelay
			}
		}
	}
	return fmt.Errorf("重试 %d 次后仍失败: %v", cfg.MaxAttempts, lastErr)
}
