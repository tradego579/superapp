package auth

import (
	"testing"
	"time"
)

// GenerateForApp 是这次为 auth-center 多 App 共用场景加的签发入口，
// 这里只覆盖最关键的行为：按请求指定的 app_id 落进 Token、为空时回落配置值、
// 以及 Generate 的行为不变（回落 JWTConfig.AppID）。
func TestGenerateForApp(t *testing.T) {
	cfg := &JWTConfig{
		SecretKey: "test-secret",
		Issuer:    "auth-center",
		Expire:    time.Hour,
		AppID:     "photo-idphoto",
	}

	// 按请求指定 app_id：Token 里应是 health-recorder，而不是配置里的 photo-idphoto
	token, _, err := cfg.GenerateForApp(42, "13800138000", "health-recorder")
	if err != nil {
		t.Fatalf("GenerateForApp: %v", err)
	}
	u, err := cfg.Parse(token)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if u.UserID != 42 || u.Mobile != "13800138000" {
		t.Fatalf("unexpected user: %+v", u)
	}
	if u.AppID != "health-recorder" {
		t.Fatalf("AppID = %q, want health-recorder", u.AppID)
	}

	// appID 为空时回落 JWTConfig.AppID，与 Generate 行为一致
	token2, _, err := cfg.GenerateForApp(42, "13800138000", "")
	if err != nil {
		t.Fatalf("GenerateForApp empty appID: %v", err)
	}
	u2, err := cfg.Parse(token2)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if u2.AppID != "photo-idphoto" {
		t.Fatalf("fallback AppID = %q, want photo-idphoto", u2.AppID)
	}

	token3, _, err := cfg.Generate(42, "13800138000")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	u3, err := cfg.Parse(token3)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if u3.AppID != "photo-idphoto" {
		t.Fatalf("Generate AppID = %q, want photo-idphoto", u3.AppID)
	}
}
