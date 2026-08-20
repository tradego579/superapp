package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/lumen/photo/photo-api/internal/model"
	"github.com/lumen/photo/photo-api/internal/svc"
)

type adminPayCreateReq struct {
	Channel     string  `json:"channel"`
	OrderNo     string  `json:"orderNo"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
	AppID       string  `json:"appId"`
	UserID      int64   `json:"userId"`
}

type adminPayCreateResp struct {
	TransactionNo string  `json:"transactionNo"`
	OrderNo       string  `json:"orderNo"`
	PayURL        string  `json:"payURL"`
	Status        string  `json:"status"`
	Amount        float64 `json:"amount"`
}

type adminPayQueryResp struct {
	TransactionNo string  `json:"transactionNo"`
	OrderNo       string  `json:"orderNo"`
	Status        string  `json:"status"`
	ThirdPartyNo  string  `json:"thirdPartyNo"`
	Amount        float64 `json:"amount"`
	PaidAt        string  `json:"paidAt"`
}

type adminAPIEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func getOrder(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		o, err := findUserOrder(svcCtx, cu.UserID, pathParam(r, "id"))
		if err != nil {
			fail(w, 404, "订单不存在")
			return
		}
		ok(w, orderPublic(svcCtx, o))
	}
}

func syncOrder(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		o, err := findUserOrder(svcCtx, cu.UserID, pathParam(r, "id"))
		if err != nil {
			fail(w, 404, "订单不存在")
			return
		}
		if o.Status != "paid" && o.Channel == "alipay" {
			if q, qerr := adminQueryPay(svcCtx, o.OrderNo); qerr == nil && q.Status == "success" {
				_ = fulfillPaidOrder(svcCtx, o, "ALIPAY-"+o.OrderNo, "alipay")
				_ = svcCtx.DB.Where("id = ?", o.ID).First(o)
			}
		}
		ok(w, orderPublic(svcCtx, o))
	}
}

func payWithAlipay(svcCtx *svc.ServiceContext, w http.ResponseWriter, o *model.AppOrder) {
	created, err := adminCreatePay(svcCtx, o)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if created.Status == "success" {
		ok(w, fulfillPaidOrder(svcCtx, o, "ALIPAY-"+o.OrderNo, "alipay"))
		return
	}
	if created.PayURL == "" {
		fail(w, 500, "支付宝下单失败")
		return
	}
	ok(w, map[string]interface{}{
		"id":       o.ID,
		"orderNo":  o.OrderNo,
		"amount":   o.Amount,
		"status":   "pending",
		"channel":  "alipay",
		"payURL":   created.PayURL,
		"planCode": o.PlanCode,
	})
}

func findUserOrder(svcCtx *svc.ServiceContext, userID int64, key string) (*model.AppOrder, error) {
	var o model.AppOrder
	q := svcCtx.DB.Where("user_id = ?", userID)
	if id, err := strconv.ParseInt(key, 10, 64); err == nil && id > 0 && !strings.HasPrefix(key, "P") {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("order_no = ?", key)
	}
	if err := q.First(&o).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func orderPublic(svcCtx *svc.ServiceContext, o *model.AppOrder) map[string]interface{} {
	planName := o.PlanCode
	var plan model.MemberPlan
	if err := svcCtx.DB.Where("code = ?", o.PlanCode).First(&plan).Error; err == nil {
		planName = plan.Name
	}
	out := map[string]interface{}{
		"id":       o.ID,
		"orderNo":  o.OrderNo,
		"appId":    firstNonEmpty(o.AppID, photoAppID(svcCtx)),
		"amount":   o.Amount,
		"planCode": o.PlanCode,
		"planName": planName,
		"status":   o.Status,
		"channel":  o.Channel,
	}
	if o.Status == "paid" {
		ms := memberStatus(svcCtx, o.UserID)
		out["isVip"] = ms["isVip"]
		out["expire"] = ms["expire"]
	}
	return out
}

func paidOrderResp(svcCtx *svc.ServiceContext, o *model.AppOrder) map[string]interface{} {
	out := orderPublic(svcCtx, o)
	out["status"] = "paid"
	out["isVip"] = true
	return out
}

func fulfillPaidOrder(svcCtx *svc.ServiceContext, o *model.AppOrder, protocol, bankCode string) map[string]interface{} {
	now := time.Now()
	if o.Status != "paid" {
		o.Status = "paid"
		o.PaidAt = &now
		_ = svcCtx.DB.Save(o)
	}
	var exist model.MemberSubscription
	if err := svcCtx.DB.Where("user_id = ? AND status IN ?", o.UserID, []string{"trial", "active"}).
		Order("id desc").First(&exist).Error; err == nil {
		expire := ""
		if exist.CurrentPeriodEnd != nil {
			expire = exist.CurrentPeriodEnd.Format("2006-01-02")
		}
		return map[string]interface{}{
			"orderNo":  o.OrderNo,
			"status":   "paid",
			"isVip":    true,
			"expire":   expire,
			"planName": exist.PlanName,
		}
	}
	var plan model.MemberPlan
	_ = svcCtx.DB.Where("code = ?", o.PlanCode).First(&plan)
	periodEnd := planPeriodEnd(now, plan)
	status := "active"
	if plan.PlanType == "trial" {
		status = "trial"
	}
	if protocol == "" {
		protocol = "MOCK" + o.OrderNo
	}
	sub := model.MemberSubscription{
		UserID:           o.UserID,
		PlanCode:         plan.Code,
		PlanName:         plan.Name,
		Status:           status,
		RenewAmount:      plan.RenewPrice,
		ProtocolNo:       protocol,
		BankCode:         bankCode,
		SignedAt:         &now,
		CurrentPeriodEnd: &periodEnd,
		NextChargeAt:     &periodEnd,
	}
	if status == "trial" {
		sub.TrialEndAt = &periodEnd
	}
	_ = svcCtx.DB.Create(&sub)
	return map[string]interface{}{
		"orderNo":  o.OrderNo,
		"status":   "paid",
		"isVip":    true,
		"expire":   periodEnd.Format("2006-01-02"),
		"planName": plan.Name,
	}
}

func adminCreatePay(svcCtx *svc.ServiceContext, o *model.AppOrder) (*adminPayCreateResp, error) {
	appID := firstNonEmpty(o.AppID, photoAppID(svcCtx))
	body, _ := json.Marshal(adminPayCreateReq{
		Channel:     "alipay",
		OrderNo:     o.OrderNo,
		Amount:      o.Amount,
		Description: "最美证件照会员 " + o.PlanCode,
		AppID:       appID,
		UserID:      o.UserID,
	})
	raw, err := adminPayRequest(svcCtx, http.MethodPost, "/internal/v1/pay/create", body)
	if err != nil {
		return nil, err
	}
	var out adminPayCreateResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func adminQueryPay(svcCtx *svc.ServiceContext, orderNo string) (*adminPayQueryResp, error) {
	raw, err := adminPayRequest(svcCtx, http.MethodGet, "/internal/v1/pay/query?orderNo="+orderNo, nil)
	if err != nil {
		return nil, err
	}
	var out adminPayQueryResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func adminPayRequest(svcCtx *svc.ServiceContext, method, path string, body []byte) (json.RawMessage, error) {
	base := strings.TrimRight(svcCtx.Config.Pay.AdminURL, "/")
	if base == "" {
		base = "http://127.0.0.1:9001"
	}
	var rdr io.Reader
	if len(body) > 0 {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, base+path, rdr)
	if err != nil {
		return nil, err
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("支付服务不可用")
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var env adminAPIEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("支付服务响应异常")
	}
	if env.Code != 0 {
		msg := env.Message
		if msg == "" {
			msg = "支付下单失败"
		}
		return nil, fmt.Errorf("%s", msg)
	}
	if len(env.Data) == 0 || string(env.Data) == "null" {
		return []byte("{}"), nil
	}
	return env.Data, nil
}
