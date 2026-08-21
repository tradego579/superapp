package payment

import "context"

// SubscriptionProvider 银行卡协议支付 / 按月代扣能力（宝付协议支付）
type SubscriptionProvider interface {
	Provider
	// PreBindCard 预绑卡（发短信），txn_type=01
	PreBindCard(ctx context.Context, req PreBindCardReq) (PreBindCardResp, error)
	// ConfirmBindCard 确认绑卡，txn_type=02，返回协议号
	ConfirmBindCard(ctx context.Context, req ConfirmBindCardReq) (ConfirmBindCardResp, error)
	// ProtocolPay 协议号直接支付（首次/续费代扣），txn_type=08
	ProtocolPay(ctx context.Context, req ProtocolPayReq) (ProtocolPayResp, error)
	// UnbindCard 解绑，txn_type=04
	UnbindCard(ctx context.Context, req UnbindCardReq) (UnbindCardResp, error)
}

type PreBindCardReq struct {
	MsgID       string // 商户流水，唯一
	BankCode    string // 银行编码，如 建设银行 CCB
	AccNo       string // 卡号
	IDCard      string // 身份证号
	IDHolder    string // 持卡人姓名
	Mobile      string // 银行预留手机号
	CardType    string // 01 借记 02 贷记，按宝付枚举
	NotifyURL   string
	ClientIP    string
}

type PreBindCardResp struct {
	UniqueCode string // 后续确认绑卡用
	MsgID      string
	Raw        map[string]string
}

type ConfirmBindCardReq struct {
	MsgID      string
	UniqueCode string // 预绑卡返回 + 短信码组合，按宝付规则组装
	SMSCode    string
}

type ConfirmBindCardResp struct {
	ProtocolNo string // 签约协议号，后续代扣凭据
	BankCode   string
	BankName   string
	CardTail   string // 卡号后四位（脱敏展示）
	MsgID      string
	Raw        map[string]string
}

type ProtocolPayReq struct {
	OrderNo    string  // 商户订单号
	ProtocolNo string  // 签约协议号
	AmountYuan float64 // 元，内部转分
	NotifyURL  string
	GoodsName  string
}

type ProtocolPayResp struct {
	OrderNo      string
	ThirdPartyNo string
	Status       string // pending / success / failed
	AmountYuan   float64
	Raw          map[string]string
}

type UnbindCardReq struct {
	MsgID      string
	ProtocolNo string
}

type UnbindCardResp struct {
	Success bool
	Raw     map[string]string
}
