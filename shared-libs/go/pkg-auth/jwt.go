// Package auth 是从 photo-api 和 admin-api 两份重复的 pkg/auth/jwt.go 合并而来的
// 统一 JWT 签发/校验实现。目标：全平台的认证逻辑只维护这一份。
//
// 为了让现有两个服务只需要改一行 import 就能接入（不需要重写调用代码），这里同时保留了
// C 端风格命名（Generate / Parse / WithUser / GetUser，来自 photo-api）和管理端风格命名
// （GenerateToken / ParseToken / WithUserContext / GetUserContext，来自 admin-api），
// 两套 API 最终走的是同一份实现。新代码建议直接用 C 端风格命名（更短）。
package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 是签发的 JWT payload。AppID 用于多 App 场景下标识令牌归属，
// 单 App 部署可以不填。
type Claims struct {
	UserID   int64    `json:"user_id"`
	AppID    string   `json:"app_id,omitempty"`
	Mobile   string   `json:"mobile,omitempty"`
	Username string   `json:"username,omitempty"`
	Roles    []string `json:"roles,omitempty"`
	jwt.RegisteredClaims
}

// JWTClaims 是 Claims 的别名，兼容 admin-api 迁移过来的代码。
type JWTClaims = Claims

// UserContext 是从 Token 中解出来、挂在 request context 上的用户信息。
type UserContext struct {
	UserID   int64
	AppID    string
	Mobile   string
	Username string
	Roles    []string
}

// IsAdmin 判断是否具备管理员角色（迁移自 admin-api）。
func (u *UserContext) IsAdmin() bool {
	for _, r := range u.Roles {
		if r == "super_admin" || r == "admin" {
			return true
		}
	}
	return false
}

// HasRole 判断是否具备指定角色（迁移自 admin-api）。
func (u *UserContext) HasRole(role string) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// JWTConfig 是签发/校验 Token 的配置。AppID 建议由各 App 在初始化时填入，
// 签发的 Token 会自动带上，方便 auth-center 落地后按 app_id 做隔离与吊销。
type JWTConfig struct {
	SecretKey string
	Issuer    string
	Expire    time.Duration
	AppID     string
}

func (c *JWTConfig) newClaims(u *UserContext) Claims {
	exp := time.Now().Add(c.Expire)
	appID := u.AppID
	if appID == "" {
		appID = c.AppID
	}
	return Claims{
		UserID:   u.UserID,
		AppID:    appID,
		Mobile:   u.Mobile,
		Username: u.Username,
		Roles:    u.Roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			Issuer:    c.Issuer,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
}

func (c *JWTConfig) sign(u *UserContext) (string, time.Time, error) {
	claims := c.newClaims(u)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := token.SignedString([]byte(c.SecretKey))
	return s, claims.ExpiresAt.Time, err
}

func (c *JWTConfig) verify(tokenString string) (*UserContext, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(c.SecretKey), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return &UserContext{
		UserID:   claims.UserID,
		AppID:    claims.AppID,
		Mobile:   claims.Mobile,
		Username: claims.Username,
		Roles:    claims.Roles,
	}, nil
}

// ---- C 端风格命名（沿用自 photo-api，新代码优先用这套） ----

// Generate 签发一个只带 UserID/Mobile 的 Token。
func (c *JWTConfig) Generate(userID int64, mobile string) (string, time.Time, error) {
	return c.sign(&UserContext{UserID: userID, Mobile: mobile})
}

// GenerateForApp 在 Generate 的基础上允许按请求指定 app_id：auth-center 同时服务
// 多个 App 时，每个登录请求带自己的 app_id，签发的 Token 归属到对应 App。
// appID 为空时回落到 JWTConfig.AppID（与 newClaims 的回落逻辑一致，即与 Generate
// 行为完全相同），老调用方不受影响。
func (c *JWTConfig) GenerateForApp(userID int64, mobile, appID string) (string, time.Time, error) {
	return c.sign(&UserContext{UserID: userID, Mobile: mobile, AppID: appID})
}

// Parse 校验并解析 Token。
func (c *JWTConfig) Parse(tokenString string) (*UserContext, error) {
	return c.verify(tokenString)
}

// ExtractBearer 从 Authorization 头中取出 Bearer Token。
func ExtractBearer(h string) string {
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	return h
}

// ---- 管理端风格命名（沿用自 admin-api，兼容旧调用） ----

// GenerateToken 签发一个带 Username/Roles 的管理端 Token。
func (c *JWTConfig) GenerateToken(userID int64, username string, roles []string) (string, time.Time, error) {
	return c.sign(&UserContext{UserID: userID, Username: username, Roles: roles})
}

// ParseToken 是 Parse 的别名。
func (c *JWTConfig) ParseToken(tokenString string) (*UserContext, error) {
	return c.verify(tokenString)
}

// ExtractToken 是 ExtractBearer 的别名。
func ExtractToken(authHeader string) string {
	return ExtractBearer(authHeader)
}

// ---- context 帮助函数：两套命名都保留 ----

type ctxKey struct{}

func WithUser(ctx context.Context, u *UserContext) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

func GetUser(ctx context.Context) (*UserContext, bool) {
	u, ok := ctx.Value(ctxKey{}).(*UserContext)
	return u, ok
}

func WithUserContext(ctx context.Context, u *UserContext) context.Context {
	return WithUser(ctx, u)
}

func GetUserContext(ctx context.Context) (*UserContext, bool) {
	return GetUser(ctx)
}
