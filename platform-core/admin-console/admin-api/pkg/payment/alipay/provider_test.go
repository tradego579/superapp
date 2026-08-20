package alipay

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/url"
	"strings"
	"testing"

	"github.com/jishijipu/jishijipu-admin/admin-api/pkg/payment"
)

func TestSandboxCreateWithoutKeys(t *testing.T) {
	p := NewProvider(Config{Sandbox: true})
	resp, err := p.CreatePayment(context.Background(), payment.CreatePaymentReq{
		OrderNo:     "T1001",
		Amount:      0.01,
		Description: "试单",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.PayURL == "" || resp.Status != "pending" {
		t.Fatalf("unexpected %#v", resp)
	}
}

func TestSignContentIncludesSignTypeForRequest(t *testing.T) {
	params := map[string]string{
		"app_id":     "2021006129688647",
		"biz_content": `{"out_trade_no":"P1","product_code":"QUICK_WAP_WAY","total_amount":"6.90"}`,
		"charset":    "utf-8",
		"format":     "JSON",
		"method":     "alipay.trade.wap.pay",
		"sign_type":  "RSA2",
		"timestamp":  "2026-08-13 19:45:31",
		"version":    "1.0",
		"sign":       "should-skip",
	}
	got := signContent(params, false)
	if !strings.Contains(got, "sign_type=RSA2") {
		t.Fatalf("request sign must include sign_type, got %s", got)
	}
	if strings.Contains(got, "sign=") {
		t.Fatalf("request sign must skip sign, got %s", got)
	}
	notify := signContent(params, true)
	if strings.Contains(notify, "sign_type=") {
		t.Fatalf("notify verify must skip sign_type, got %s", notify)
	}
}

func TestSignAndVerifyNotify(t *testing.T) {
	pri, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	priPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(pri)})
	pubDER, err := x509.MarshalPKIXPublicKey(&pri.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})

	cfg := Config{
		AppID:           "2021001",
		PrivateKey:      string(priPEM),
		AlipayPublicKey: string(pubPEM),
		Sandbox:         true,
	}
	c := NewClient(cfg)
	payURL, err := c.BuildWapPayURL("T2002", 9.9, "会员", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(payURL, "alipay") && !strings.Contains(payURL, "gateway.do") {
		t.Fatalf("pay url %s", payURL)
	}

	params := map[string]string{
		"out_trade_no":  "T2002",
		"trade_no":      "2026081320001",
		"total_amount":  "9.90",
		"trade_status":  "TRADE_SUCCESS",
		"app_id":        "2021001",
		"seller_id":     "2088",
	}
	sig, err := c.sign(params)
	if err != nil {
		t.Fatal(err)
	}
	params["sign"] = sig
	params["sign_type"] = "RSA2"
	if err := c.VerifyNotify(params); err != nil {
		t.Fatal(err)
	}
	q := url.Values{}
	q.Set("out_trade_no", "T2002")
	q.Set("trade_no", "2026081320001")
	q.Set("total_amount", "9.90")
	q.Set("trade_status", "TRADE_SUCCESS")
	q.Set("app_id", "2021001")
	q.Set("seller_id", "2088")
	q.Set("sign", sig)
	q.Set("sign_type", "RSA2")
	body := q.Encode()
	p := NewProvider(cfg)
	n, err := p.ParseNotify(context.Background(), []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if !n.Success || n.TransactionNo != "T2002" {
		t.Fatalf("%+v", n)
	}
}
