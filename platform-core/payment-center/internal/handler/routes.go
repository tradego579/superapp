package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/lumen/superapp-payment-center/internal/svc"
	"github.com/lumen/superapp-shared-go/pkg-payment"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"

	"github.com/zeromicro/go-zero/rest"
)

// RegisterRoutes 这一层是新写的（支付库 pkg-payment 只是个 Go 包，没有独立的 HTTP
// 接口），路由风格照抄 photo-idphoto/api 和 auth-center 已经在用的 hand-written
// closure + rest.Route 写法。下面每个 handler 都只是把 HTTP 请求体解析成
// pkg-payment 里已经定义好的 Req struct，再原样调 Manager/Provider 的方法——
// 没有重新实现任何签名/金额换算逻辑，那些都在共享库
// shared-libs/go/pkg-payment 里（支付实现全仓库只有那一份）。
func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: healthHandler()},

		{Method: http.MethodPost, Path: "/internal/v1/pay/create", Handler: createPayment(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/pay/refund", Handler: refund(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/pay/query", Handler: query(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/pay/notify/:channel", Handler: notify(svcCtx)},

		{Method: http.MethodPost, Path: "/internal/v1/pay/protocol/prebind", Handler: prebindCard(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/pay/protocol/confirm", Handler: confirmBindCard(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/pay/protocol/pay", Handler: protocolPay(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/pay/protocol/unbind", Handler: unbindCard(svcCtx)},
	})
}

func write(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func ok(w http.ResponseWriter, data interface{}) {
	write(w, http.StatusOK, commontypes.Success(data))
}

func fail(w http.ResponseWriter, code int, msg string) {
	write(w, http.StatusOK, commontypes.Error(code, msg))
}

func decode(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]string{"service": "payment-center"})
	}
}

// pathParam 取 :channel 这类路径参数。photo-idphoto/api 的
// internal/handler/routes.go 里对 go-zero rest.Server 的 :type/:id 路径参数
// 也是用「先试 r.PathValue，再退化成手动切 URL 路径」这套写法（不是直接信
// go-zero 的 httpx.Vars），这里跟着照抄保持一致，避免自己猜错 go-zero 内部
// 到底怎么传路径参数。
func pathParam(r *http.Request, key string) string {
	if v := r.PathValue(key); v != "" {
		return v
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

// resolveProvider channel 不传时默认 "baofu"（对齐 admin-api 配置里
// Payment.DefaultChannel 目前的值）；找不到就把 Manager 里已注册的渠道报错返回，
// 方便排查（比如忘了在 etc/payment-center.yaml 打开 Baofu.Enabled/Sandbox）。
func resolveProvider(svcCtx *svc.ServiceContext, channel string) (payment.Provider, error) {
	if channel == "" {
		channel = "baofu"
	}
	return svcCtx.PaymentManager.Get(channel)
}

func resolveSubscriptionProvider(svcCtx *svc.ServiceContext, channel string) (payment.SubscriptionProvider, error) {
	p, err := resolveProvider(svcCtx, channel)
	if err != nil {
		return nil, err
	}
	sp, ok := p.(payment.SubscriptionProvider)
	if !ok {
		return nil, errNotSubscriptionProvider(p.Name())
	}
	return sp, nil
}

type notSubscriptionProviderError struct{ name string }

func (e *notSubscriptionProviderError) Error() string {
	return "provider " + e.name + " 不支持协议支付（PreBindCard/ConfirmBindCard/ProtocolPay/UnbindCard）"
}

func errNotSubscriptionProvider(name string) error {
	return &notSubscriptionProviderError{name: name}
}

func createPayment(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Channel       string  `json:"channel"`
			OrderNo       string  `json:"order_no"`
			Amount        float64 `json:"amount"`
			Currency      string  `json:"currency"`
			PaymentMethod string  `json:"payment_method"`
			Description   string  `json:"description"`
			NotifyURL     string  `json:"notify_url"`
		}
		if err := decode(r, &req); err != nil {
			fail(w, 400, "请求体解析失败: "+err.Error())
			return
		}
		p, err := resolveProvider(svcCtx, req.Channel)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		resp, err := p.CreatePayment(r.Context(), payment.CreatePaymentReq{
			OrderNo:       req.OrderNo,
			Amount:        req.Amount,
			Currency:      req.Currency,
			PaymentMethod: req.PaymentMethod,
			Description:   req.Description,
			NotifyURL:     req.NotifyURL,
		})
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, resp)
	}
}

func refund(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Channel       string  `json:"channel"`
			TransactionNo string  `json:"transaction_no"`
			RefundNo      string  `json:"refund_no"`
			Amount        float64 `json:"amount"`
			Reason        string  `json:"reason"`
		}
		if err := decode(r, &req); err != nil {
			fail(w, 400, "请求体解析失败: "+err.Error())
			return
		}
		p, err := resolveProvider(svcCtx, req.Channel)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		resp, err := p.Refund(r.Context(), payment.RefundReq{
			TransactionNo: req.TransactionNo,
			RefundNo:      req.RefundNo,
			Amount:        req.Amount,
			Reason:        req.Reason,
		})
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, resp)
	}
}

func query(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Channel       string `json:"channel"`
			TransactionNo string `json:"transaction_no"`
			ThirdPartyNo  string `json:"third_party_no"`
		}
		if err := decode(r, &req); err != nil {
			fail(w, 400, "请求体解析失败: "+err.Error())
			return
		}
		p, err := resolveProvider(svcCtx, req.Channel)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		resp, err := p.Query(r.Context(), payment.QueryReq{
			TransactionNo: req.TransactionNo,
			ThirdPartyNo:  req.ThirdPartyNo,
		})
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, resp)
	}
}

// notify 网关异步回调：宝付这类网关是表单编码（key=value&key=value），不是 JSON，
// 所以这里不用 decode()，原样把 body 传给 Provider.ParseNotify（内部按各渠道
// 自己的格式解析 + 验签，见 shared-libs/go/pkg-payment/baofu/provider.go 的 ParseNotify）。
// :channel 走 path 参数（比如 /internal/v1/pay/notify/baofu），因为异步回调 URL
// 是网关直接调用的，没法带 JSON body 里的 channel 字段。
func notify(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		channel := pathParam(r, "channel")
		p, err := resolveProvider(svcCtx, channel)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			fail(w, 400, "读取回调请求体失败")
			return
		}
		result, err := p.ParseNotify(r.Context(), body)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		ok(w, result)
	}
}

func prebindCard(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Channel   string `json:"channel"`
			MsgID     string `json:"msg_id"`
			BankCode  string `json:"bank_code"`
			AccNo     string `json:"acc_no"`
			IDCard    string `json:"id_card"`
			IDHolder  string `json:"id_holder"`
			Mobile    string `json:"mobile"`
			CardType  string `json:"card_type"`
			NotifyURL string `json:"notify_url"`
			ClientIP  string `json:"client_ip"`
		}
		if err := decode(r, &req); err != nil {
			fail(w, 400, "请求体解析失败: "+err.Error())
			return
		}
		sp, err := resolveSubscriptionProvider(svcCtx, req.Channel)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		resp, err := sp.PreBindCard(r.Context(), payment.PreBindCardReq{
			MsgID:     req.MsgID,
			BankCode:  req.BankCode,
			AccNo:     req.AccNo,
			IDCard:    req.IDCard,
			IDHolder:  req.IDHolder,
			Mobile:    req.Mobile,
			CardType:  req.CardType,
			NotifyURL: req.NotifyURL,
			ClientIP:  req.ClientIP,
		})
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, resp)
	}
}

func confirmBindCard(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Channel    string `json:"channel"`
			MsgID      string `json:"msg_id"`
			UniqueCode string `json:"unique_code"`
			SMSCode    string `json:"sms_code"`
		}
		if err := decode(r, &req); err != nil {
			fail(w, 400, "请求体解析失败: "+err.Error())
			return
		}
		sp, err := resolveSubscriptionProvider(svcCtx, req.Channel)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		resp, err := sp.ConfirmBindCard(r.Context(), payment.ConfirmBindCardReq{
			MsgID:      req.MsgID,
			UniqueCode: req.UniqueCode,
			SMSCode:    req.SMSCode,
		})
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, resp)
	}
}

func protocolPay(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Channel    string  `json:"channel"`
			OrderNo    string  `json:"order_no"`
			ProtocolNo string  `json:"protocol_no"`
			AmountYuan float64 `json:"amount_yuan"`
			NotifyURL  string  `json:"notify_url"`
			GoodsName  string  `json:"goods_name"`
		}
		if err := decode(r, &req); err != nil {
			fail(w, 400, "请求体解析失败: "+err.Error())
			return
		}
		sp, err := resolveSubscriptionProvider(svcCtx, req.Channel)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		resp, err := sp.ProtocolPay(r.Context(), payment.ProtocolPayReq{
			OrderNo:    req.OrderNo,
			ProtocolNo: req.ProtocolNo,
			AmountYuan: req.AmountYuan,
			NotifyURL:  req.NotifyURL,
			GoodsName:  req.GoodsName,
		})
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, resp)
	}
}

func unbindCard(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Channel    string `json:"channel"`
			MsgID      string `json:"msg_id"`
			ProtocolNo string `json:"protocol_no"`
		}
		if err := decode(r, &req); err != nil {
			fail(w, 400, "请求体解析失败: "+err.Error())
			return
		}
		sp, err := resolveSubscriptionProvider(svcCtx, req.Channel)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		resp, err := sp.UnbindCard(r.Context(), payment.UnbindCardReq{
			MsgID:      req.MsgID,
			ProtocolNo: req.ProtocolNo,
		})
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, resp)
	}
}
