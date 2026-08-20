package baofu

import (
	"context"
	"testing"

	"github.com/jishijipu/jishijipu-admin/admin-api/pkg/payment"
)

func TestSandboxMonthlyFlow(t *testing.T) {
	p, err := NewProvider(Config{Enabled: true, Sandbox: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	pre, err := p.PreBindCard(ctx, payment.PreBindCardReq{
		BankCode: "CCB",
		AccNo:    "6217000012345678",
		IDCard:   "110101199001011234",
		IDHolder: "张三",
		Mobile:   "13800138000",
	})
	if err != nil {
		t.Fatal(err)
	}
	if pre.UniqueCode == "" {
		t.Fatal("empty unique_code")
	}

	conf, err := p.ConfirmBindCard(ctx, payment.ConfirmBindCardReq{
		UniqueCode: pre.UniqueCode,
		SMSCode:    "123456",
	})
	if err != nil {
		t.Fatal(err)
	}
	if conf.ProtocolNo == "" {
		t.Fatal("empty protocol_no")
	}

	pay, err := p.ProtocolPay(ctx, payment.ProtocolPayReq{
		OrderNo:    "TEST_ORDER_001",
		ProtocolNo: conf.ProtocolNo,
		AmountYuan: 0.01,
		GoodsName:  "三天试用",
	})
	if err != nil {
		t.Fatal(err)
	}
	if pay.Status != "success" {
		t.Fatalf("pay status=%s raw=%v", pay.Status, pay.Raw)
	}

	// 模拟下月续费
	renew, err := p.ProtocolPay(ctx, payment.ProtocolPayReq{
		OrderNo:    "TEST_ORDER_RENEW",
		ProtocolNo: conf.ProtocolNo,
		AmountYuan: 99,
		GoodsName:  "连续包月",
	})
	if err != nil {
		t.Fatal(err)
	}
	if renew.Status != "success" {
		t.Fatalf("renew status=%s", renew.Status)
	}

	ub, err := p.UnbindCard(ctx, payment.UnbindCardReq{ProtocolNo: conf.ProtocolNo})
	if err != nil || !ub.Success {
		t.Fatalf("unbind err=%v ok=%v", err, ub.Success)
	}
}
