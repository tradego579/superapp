package baofu

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Config 宝付协议支付商户配置
type Config struct {
	Enabled               bool
	MemberID              string
	TerminalID            string
	Version               string // 默认 4.0.0.0
	GatewayURL            string
	NotifyURL             string
	MerchantPrivateKeyPEM string // 或使用 Path
	BaofuPublicKeyPEM     string
	MerchantPrivateKeyPath string
	BaofuPublicKeyPath     string
	Sandbox               bool // true：不请求真实网关，返回模拟协议号
}

type Client struct {
	cfg        Config
	httpClient *http.Client
	priKey     *rsa.PrivateKey
	pubKey     *rsa.PublicKey
}

func NewClient(cfg Config) (*Client, error) {
	if cfg.Version == "" {
		cfg.Version = "4.0.0.0"
	}
	c := &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	if cfg.Sandbox {
		return c, nil
	}
	if !cfg.Enabled {
		return c, nil
	}
	priPEM, err := loadPEM(cfg.MerchantPrivateKeyPEM, cfg.MerchantPrivateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("baofu merchant private key: %w", err)
	}
	pubPEM, err := loadPEM(cfg.BaofuPublicKeyPEM, cfg.BaofuPublicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("baofu public key: %w", err)
	}
	pri, err := parsePrivateKey(priPEM)
	if err != nil {
		return nil, err
	}
	pub, err := parsePublicKey(pubPEM)
	if err != nil {
		return nil, err
	}
	c.priKey = pri
	c.pubKey = pub
	return c, nil
}

func loadPEM(inline, path string) ([]byte, error) {
	if strings.TrimSpace(inline) != "" {
		return []byte(inline), nil
	}
	if path == "" {
		return nil, fmt.Errorf("empty key")
	}
	return os.ReadFile(path)
}

func parsePrivateKey(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("invalid private pem")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	keyAny, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := keyAny.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not rsa private key")
	}
	return key, nil
}

func parsePublicKey(pemBytes []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("invalid public pem")
	}
	if pub, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		if k, ok := pub.(*rsa.PublicKey); ok {
			return k, nil
		}
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, err
	}
	k, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not rsa public key")
	}
	return k, nil
}

// SignRSA 对参数按 key 排序后拼接，SHA1withRSA 签名并 Base64
func (c *Client) SignRSA(params map[string]string) (string, error) {
	if c.cfg.Sandbox {
		return "SANDBOX_SIGNATURE", nil
	}
	if c.priKey == nil {
		return "", fmt.Errorf("private key not loaded")
	}
	plain := joinSorted(params)
	h := sha1.Sum([]byte(plain))
	sig, err := rsa.SignPKCS1v15(rand.Reader, c.priKey, crypto.SHA1, h[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func (c *Client) VerifyRSA(params map[string]string, signature string) error {
	if c.cfg.Sandbox {
		return nil
	}
	if c.pubKey == nil {
		return fmt.Errorf("public key not loaded")
	}
	raw, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return err
	}
	copyParams := map[string]string{}
	for k, v := range params {
		if k == "signature" {
			continue
		}
		copyParams[k] = v
	}
	plain := joinSorted(copyParams)
	h := sha1.Sum([]byte(plain))
	return rsa.VerifyPKCS1v15(c.pubKey, crypto.SHA1, h[:], raw)
}

func joinSorted(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "signature" || v == "" {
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

// PostForm 调用宝付网关；Sandbox 返回模拟成功
func (c *Client) PostForm(txnType string, biz map[string]string) (map[string]string, error) {
	if c.cfg.Sandbox || !c.cfg.Enabled {
		return sandboxResp(txnType, biz), nil
	}
	if c.cfg.GatewayURL == "" {
		return nil, fmt.Errorf("baofu GatewayURL empty")
	}
	params := map[string]string{
		"member_id":   c.cfg.MemberID,
		"terminal_id": c.cfg.TerminalID,
		"txn_type":    txnType,
		"txn_sub_type": "01",
		"version":     c.cfg.Version,
		"data_type":   "json",
	}
	for k, v := range biz {
		params[k] = v
	}
	sig, err := c.SignRSA(params)
	if err != nil {
		return nil, err
	}
	params["signature"] = sig

	form := url.Values{}
	for k, v := range params {
		form.Set(k, v)
	}
	resp, err := c.httpClient.PostForm(c.cfg.GatewayURL, form)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body := make([]byte, 0, 4096)
	buf := make([]byte, 1024)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			body = append(body, buf[:n]...)
		}
		if rerr != nil {
			break
		}
	}
	return parseKV(string(body)), nil
}

func parseKV(s string) map[string]string {
	out := map[string]string{}
	for _, part := range strings.Split(s, "&") {
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			v, _ := url.QueryUnescape(kv[1])
			out[kv[0]] = v
		}
	}
	return out
}

func sandboxResp(txnType string, biz map[string]string) map[string]string {
	now := time.Now().Format("2006-01-02 15:04:05")
	base := map[string]string{
		"resp_code":     "S",
		"biz_resp_code": "0000",
		"biz_resp_msg":  "交易成功(沙箱)",
		"send_time":     now,
		"txn_type":      txnType,
		"msg_id":        biz["msg_id"],
	}
	switch txnType {
	case "01": // 预绑卡
		base["unique_code"] = "SBX_UC_" + strconv.FormatInt(time.Now().UnixNano(), 36)
	case "02": // 确认绑卡
		base["protocol_no"] = "SBX_PROTO_" + strconv.FormatInt(time.Now().UnixNano(), 36)
		base["bank_code"] = biz["bank_code"]
	case "08": // 直接支付
		base["order_id"] = "SBX_OID_" + strconv.FormatInt(time.Now().UnixNano(), 36)
		base["succ_amt"] = biz["txn_amt"]
		base["succ_time"] = now
	case "04":
		// 解绑
	case "07":
		base["order_stat"] = "S"
	}
	return base
}

func YuanToFen(yuan float64) string {
	fen := int64(yuan*100 + 0.5)
	return strconv.FormatInt(fen, 10)
}
