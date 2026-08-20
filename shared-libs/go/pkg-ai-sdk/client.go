// Package aisdk 是 platform-core/ai-engine（Python FastAPI 服务）的 Go 客户端，
// 契约见 shared-libs/contracts/ai-engine.openapi.yaml。
//
// 注意：apps/photo-idphoto/api 目前并没有用这个 SDK——它在 internal/ai/ 下用 Go
// 直接调 onnxruntime，自己实现了一遍同样的能力（抠图/证件照生成/质量检测/人脸检测），
// 跟这个 Python 服务是两份独立实现，谁都没调谁。这个 SDK 是给"以后想直接调中台
// ai-engine"的场景准备的基础设施，不是把现有调用代码换了个皮；两份实现要不要合并、
// 怎么合并，是另一个需要单独评估的架构决定（延迟/部署复杂度 vs 模型统一维护），
// 见 platform-core/ai-engine/README.md。
//
// 这份代码没有在有 Go 工具链的环境里跑过 `go build`（写这份代码的沙盒环境没装
// Go、外网也拉不到依赖），语法和字段是照着 pkg-common/pkg-auth 的写法手写的，
// 用之前请在本地跑一遍 go build + go vet。
package aisdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client 是 ai-engine 的 HTTP 客户端。
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// Option 配置 Client。
type Option func(*Client)

// WithHTTPClient 替换底层 http.Client（比如自定义超时、传输层）。
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.http = hc }
}

// WithTimeout 是 WithHTTPClient 的简化版，只改超时。
// 注意 idphoto/recolor 等接口在服务端是串行执行的重计算（全局并发信号量 = 1），
// 排队时间可能比较长，超时不要设太短。
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.http.Timeout = d }
}

// NewClient baseURL 例如 "http://127.0.0.1:8001"，token 对应服务端 INTERNAL_TOKEN。
func NewClient(baseURL, token string, opts ...Option) *Client {
	c := &Client{
		baseURL: baseURL,
		token:   token,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// envelope 对应服务端统一响应外层：
//
//	成功 {"code":0,"msg":"ok","data":{...}}
//	业务失败 {"code":<>0,"msg":"..."}（除模型未就绪外，HTTP 状态码仍是 200）
//	模型未就绪 {"code":503,"msg":"AI模型未就绪"}，HTTP 状态码 503
//	未授权 {"code":401,"msg":"unauthorized"}，HTTP 状态码 401
type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

// APIError 是服务端返回的业务错误（code != 0）。
type APIError struct {
	Code       int
	Msg        string
	HTTPStatus int
}

func (e *APIError) Error() string {
	return fmt.Sprintf("ai-engine: code=%d msg=%s (http=%d)", e.Code, e.Msg, e.HTTPStatus)
}

// ModelNotReady 判断是不是"分割模型未加载"导致的失败（对应服务端 503）。
// 调用方通常应该把这种情况当成可预期的降级，而不是硬错误。
func ModelNotReady(err error) bool {
	apiErr, ok := err.(*APIError)
	return ok && apiErr.Code == 503
}

func (c *Client) do(ctx context.Context, method, path string, reqBody, out interface{}) error {
	var body io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("ai-engine: marshal request: %w", err)
		}
		body = bytes.NewReader(b)
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("ai-engine: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if path != "/internal/v1/health" {
		httpReq.Header.Set("X-Internal-Token", c.token)
	}

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return fmt.Errorf("ai-engine: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("ai-engine: read response: %w", err)
	}

	var env envelope
	if err := json.Unmarshal(respBody, &env); err != nil {
		return fmt.Errorf("ai-engine: decode response (http=%d): %w", resp.StatusCode, err)
	}

	if env.Code != 0 {
		return &APIError{Code: env.Code, Msg: env.Msg, HTTPStatus: resp.StatusCode}
	}

	if out != nil && len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("ai-engine: decode data: %w", err)
		}
	}
	return nil
}

// ---------- health ----------

type HealthResult struct {
	Status      string `json:"status"`
	ModelLoaded bool   `json:"model_loaded"`
	ModelPath   string `json:"model_path"`
	GPU         bool   `json:"gpu"`
}

func (c *Client) Health(ctx context.Context) (*HealthResult, error) {
	var out HealthResult
	if err := c.do(ctx, http.MethodGet, "/internal/v1/health", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---------- quality ----------

type Face struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

type QualityMetrics struct {
	Brightness float64 `json:"brightness"`
	Sharpness  float64 `json:"sharpness"`
	FaceCount  int     `json:"face_count"`
}

type QualityResult struct {
	Pass    bool           `json:"pass"`
	Reasons []string       `json:"reasons"`
	Face    *Face          `json:"face"`
	Metrics QualityMetrics `json:"metrics"`
}

func (c *Client) CheckQuality(ctx context.Context, imagePath string) (*QualityResult, error) {
	var out QualityResult
	req := map[string]string{"image_path": imagePath}
	if err := c.do(ctx, http.MethodPost, "/internal/v1/quality", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---------- compliance ----------

type ComplianceIssue struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Box     *Face  `json:"box"`
}

type ComplianceResult struct {
	Pass   bool              `json:"pass"`
	Issues []ComplianceIssue `json:"issues"`
}

func (c *Client) CheckCompliance(ctx context.Context, imagePath string) (*ComplianceResult, error) {
	var out ComplianceResult
	req := map[string]string{"image_path": imagePath}
	if err := c.do(ctx, http.MethodPost, "/internal/v1/compliance", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---------- idphoto ----------

// IdPhotoRequest 里没设置的字段使用服务端默认值（见 ai-engine.openapi.yaml），
// 所以这里用指针 + omitempty 区分"没传"和"传了零值"。为了少踩坑，简单场景可以
// 用 NewIdPhotoRequest 拿到一份已经填好默认值的请求。
type IdPhotoRequest struct {
	ImagePath  string `json:"image_path"`
	OutDir     string `json:"out_dir"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
	Background string `json:"background,omitempty"`
	Beautify   *bool  `json:"beautify,omitempty"`
	Watermark  *bool  `json:"watermark,omitempty"`
	HD         *bool  `json:"hd,omitempty"`
	ClothPath  string `json:"cloth_path,omitempty"`
}

// NewIdPhotoRequest 返回一份带默认值的请求（跟服务端 IdPhotoReq 的默认值保持一致：
// 295x413、蓝底、开美颜、关水印、关高清图）。
func NewIdPhotoRequest(imagePath, outDir string) *IdPhotoRequest {
	beautify := true
	watermark := false
	hd := false
	return &IdPhotoRequest{
		ImagePath:  imagePath,
		OutDir:     outDir,
		Width:      295,
		Height:     413,
		Background: "blue",
		Beautify:   &beautify,
		Watermark:  &watermark,
		HD:         &hd,
	}
}

type IdPhotoResult struct {
	ResultPath   string `json:"result_path"`
	HDPath       string `json:"hd_path"`
	ProcessingMS int    `json:"processing_ms"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
}

func (c *Client) GenerateIdPhoto(ctx context.Context, req *IdPhotoRequest) (*IdPhotoResult, error) {
	var out IdPhotoResult
	if err := c.do(ctx, http.MethodPost, "/internal/v1/idphoto", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---------- tools: recolor / layout ----------

type RecolorRequest struct {
	ImagePath  string `json:"image_path"`
	OutDir     string `json:"out_dir"`
	Background string `json:"background"`
}

type RecolorResult struct {
	ResultPath   string `json:"result_path"`
	ProcessingMS int    `json:"processing_ms"`
}

func (c *Client) Recolor(ctx context.Context, req *RecolorRequest) (*RecolorResult, error) {
	var out RecolorResult
	if err := c.do(ctx, http.MethodPost, "/internal/v1/tools/recolor", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type LayoutRequest struct {
	ImagePath string `json:"image_path"`
	OutDir    string `json:"out_dir"`
	Count     int    `json:"count"` // 6 或 8
	PhotoW    int    `json:"photo_w,omitempty"`
	PhotoH    int    `json:"photo_h,omitempty"`
}

type LayoutResult struct {
	ResultPath   string `json:"result_path"`
	ProcessingMS int    `json:"processing_ms"`
}

func (c *Client) Layout(ctx context.Context, req *LayoutRequest) (*LayoutResult, error) {
	var out LayoutResult
	if err := c.do(ctx, http.MethodPost, "/internal/v1/layout", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
