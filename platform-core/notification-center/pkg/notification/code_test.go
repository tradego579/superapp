package notification

import "testing"

func TestRandomCodeLengthAndDigits(t *testing.T) {
	code, err := RandomCode(6)
	if err != nil {
		t.Fatalf("RandomCode: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("期望 6 位，got %q", code)
	}
	for _, ch := range code {
		if ch < '0' || ch > '9' {
			t.Fatalf("包含非数字字符: %q", code)
		}
	}
}

func TestRandomCodeInvalidLength(t *testing.T) {
	if _, err := RandomCode(0); err == nil {
		t.Fatal("长度为 0 应该报错")
	}
}

func TestRandomCodeNotConstant(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 20; i++ {
		code, err := RandomCode(6)
		if err != nil {
			t.Fatalf("RandomCode: %v", err)
		}
		seen[code] = true
	}
	// 20 次采样全撞同一个码的概率约 1e-115，真发生了说明随机源坏了
	if len(seen) < 2 {
		t.Fatal("20 次生成的验证码全部相同，随机源异常")
	}
}
