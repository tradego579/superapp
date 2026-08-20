package alipay

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type Client struct {
	cfg        Config
	httpClient *http.Client
}

func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) BuildWapPayURL(outTradeNo string, amount float64, subject, notifyURL, returnURL, quitURL string) (string, error) {
	if !c.cfg.ready() {
		return "", fmt.Errorf("alipay 未配置 APPID / 应用私钥")
	}
	biz, err := json.Marshal(map[string]string{
		"out_trade_no": outTradeNo,
		"total_amount": fmt.Sprintf("%.2f", amount),
		"subject":      subject,
		"product_code": c.cfg.productCode(),
		"quit_url":     firstNonEmpty(quitURL, c.cfg.QuitURL, DefaultQuit),
	})
	if err != nil {
		return "", err
	}
	params := c.commonParams("alipay.trade.wap.pay")
	params["notify_url"] = firstNonEmpty(notifyURL, c.cfg.NotifyURL, DefaultNotify)
	params["return_url"] = firstNonEmpty(returnURL, c.cfg.ReturnURL, DefaultReturn)
	params["biz_content"] = string(biz)
	sig, err := c.sign(params)
	if err != nil {
		return "", err
	}
	params["sign"] = sig
	return c.cfg.gateway() + "?" + encodeQuery(params), nil
}

func (c *Client) Query(outTradeNo, tradeNo string) (map[string]any, error) {
	biz := map[string]string{}
	if outTradeNo != "" {
		biz["out_trade_no"] = outTradeNo
	}
	if tradeNo != "" {
		biz["trade_no"] = tradeNo
	}
	return c.call("alipay.trade.query", biz)
}

func (c *Client) Refund(outTradeNo, refundNo string, amount float64, reason string) (map[string]any, error) {
	biz := map[string]string{
		"out_trade_no":   outTradeNo,
		"out_request_no": refundNo,
		"refund_amount":  fmt.Sprintf("%.2f", amount),
	}
	if reason != "" {
		biz["refund_reason"] = reason
	}
	return c.call("alipay.trade.refund", biz)
}

func (c *Client) call(method string, biz map[string]string) (map[string]any, error) {
	if !c.cfg.ready() {
		return nil, fmt.Errorf("alipay 未配置 APPID / 应用私钥")
	}
	raw, err := json.Marshal(biz)
	if err != nil {
		return nil, err
	}
	params := c.commonParams(method)
	params["biz_content"] = string(raw)
	sig, err := c.sign(params)
	if err != nil {
		return nil, err
	}
	params["sign"] = sig
	resp, err := c.httpClient.PostForm(c.cfg.gateway(), toValues(params))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var envelope map[string]any
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("alipay 响应不是 JSON: %s", truncate(string(body), 200))
	}
	return envelope, nil
}

func (c *Client) VerifyNotify(params map[string]string) error {
	sig := params["sign"]
	if sig == "" {
		return fmt.Errorf("alipay notify 缺少 sign")
	}
	if strings.TrimSpace(c.cfg.AlipayPublicKey) == "" {
		if c.cfg.Sandbox {
			return nil
		}
		return fmt.Errorf("alipay 未配置支付宝公钥，无法验签")
	}
	pub, err := parsePublicKey(c.cfg.AlipayPublicKey)
	if err != nil {
		return err
	}
	raw, err := base64.StdEncoding.DecodeString(sig)
	if err != nil {
		return fmt.Errorf("alipay sign base64: %w", err)
	}
	sum := sha256.Sum256([]byte(signContent(params, true)))
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, sum[:], raw); err != nil {
		return fmt.Errorf("alipay 验签失败: %w", err)
	}
	return nil
}

func (c *Client) commonParams(method string) map[string]string {
	return map[string]string{
		"app_id":    c.cfg.AppID,
		"method":    method,
		"format":    "JSON",
		"charset":   "utf-8",
		"sign_type": c.cfg.signType(),
		"timestamp": time.Now().Format("2006-01-02 15:04:05"),
		"version":   "1.0",
	}
}

func (c *Client) sign(params map[string]string) (string, error) {
	pri, err := parsePrivateKey(c.cfg.PrivateKey)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(signContent(params, false)))
	raw, err := rsa.SignPKCS1v15(rand.Reader, pri, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(raw), nil
}

func signContent(params map[string]string, notify bool) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "sign" || v == "" {
			continue
		}
		if notify && k == "sign_type" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	return strings.Join(parts, "&")
}

func encodeQuery(params map[string]string) string {
	vals := url.Values{}
	for k, v := range params {
		vals.Set(k, v)
	}
	return vals.Encode()
}

func toValues(params map[string]string) url.Values {
	vals := url.Values{}
	for k, v := range params {
		vals.Set(k, v)
	}
	return vals
}

func wrapPEM(raw, kind string) []byte {
	s := strings.TrimSpace(raw)
	if strings.Contains(s, "BEGIN") {
		return []byte(s)
	}
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")
	var b strings.Builder
	fmt.Fprintf(&b, "-----BEGIN %s-----\n", kind)
	for i := 0; i < len(s); i += 64 {
		end := i + 64
		if end > len(s) {
			end = len(s)
		}
		b.WriteString(s[i:end])
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "-----END %s-----\n", kind)
	return []byte(b.String())
}

func parsePrivateKey(raw string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(wrapPEM(raw, "PRIVATE KEY"))
	if block == nil {
		block, _ = pem.Decode(wrapPEM(raw, "RSA PRIVATE KEY"))
	}
	if block == nil {
		return nil, fmt.Errorf("应用私钥不是 PEM")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	keyAny, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("应用私钥解析失败: %w", err)
	}
	key, ok := keyAny.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("应用私钥不是 RSA")
	}
	return key, nil
}

func parsePublicKey(raw string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(wrapPEM(raw, "PUBLIC KEY"))
	if block == nil {
		return nil, fmt.Errorf("支付宝公钥不是 PEM")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("支付宝公钥解析失败: %w", err)
	}
	key, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("支付宝公钥不是 RSA")
	}
	return key, nil
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
