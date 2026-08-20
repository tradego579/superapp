package medialogic

import "testing"

func TestShouldDeduct50(t *testing.T) {
	// 50%：偶数步扣量
	for step := 1; step <= 20; step++ {
		want := step%2 == 0
		if got := ShouldDeduct(50, step); got != want {
			t.Fatalf("step=%d want=%v got=%v", step, want, got)
		}
	}
}

func TestShouldDeduct0And100(t *testing.T) {
	if ShouldDeduct(0, 10) {
		t.Fatal("0% 不应扣量")
	}
	if !ShouldDeduct(100, 1) || !ShouldDeduct(100, 20) {
		t.Fatal("100% 应全部扣量")
	}
}
