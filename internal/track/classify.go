package track

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("weldtrack retryable")

// WrapRetryable 包裹底层跨层（精炼段 gateway）错误为可重试外衣。
// 注意：必须 %w 包裹原 err，否则原始错误链在此断裂（跨层传播断点），
// 上层 errors.Is 将无法识别底层原因，轨缝补焊停发。
func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	return fmt.Errorf("%s: %w: %w", op, ErrRetryable, err)
}

func IsRetryable(err error) bool {
	return errors.Is(err, ErrRetryable)
}

// ClassifyOutcome 用 errors.Is 识别 L3（精炼段 gateway）可重试外衣，
// 避免把外衣错判为终态导致轨缝补焊停发。
func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if IsRetryable(err) {
		return "retry"
	}
	return "terminal"
}
