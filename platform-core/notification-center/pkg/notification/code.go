package notification

import (
	"crypto/rand"
	"fmt"
)

// RandomCode 生成 n 位数字验证码（crypto/rand）。真实短信通道模式下由
// /sms/code/send 的 handler 调用；开发模式（Dev.SmsCode 非空）不会走到这里。
func RandomCode(n int) (string, error) {
	if n <= 0 {
		return "", fmt.Errorf("notification: 验证码长度必须为正数，got %d", n)
	}
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("notification: 生成随机验证码失败: %w", err)
	}
	for i := range b {
		b[i] = '0' + b[i]%10
	}
	return string(b), nil
}
