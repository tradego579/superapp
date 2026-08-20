package handler

import (
	"io"
	"net"
	"net/http"
	"strings"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic/payment"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func registerPaymentRoutes(server *rest.Server, svcCtx *svc.ServiceContext, wrap func(string, http.HandlerFunc) http.HandlerFunc) {
	server.AddRoutes([]rest.Route{
		// 渠道配置
		{Method: http.MethodGet, Path: "/api/v1/payment/channels", Handler: wrap("payment:channel:list", ChannelListHandler(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/payment/channels", Handler: wrap("payment:channel:add", ChannelCreateHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/payment/channels/:id", Handler: wrap("payment:channel:edit", ChannelUpdateHandler(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/payment/channels/:id", Handler: wrap("payment:channel:delete", ChannelDeleteHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/payment/channels/:id/status", Handler: wrap("payment:channel:status", ChannelStatusHandler(svcCtx))},

		// 交易流水
		{Method: http.MethodGet, Path: "/api/v1/payment/transactions", Handler: wrap("payment:transaction:list", TransactionListHandler(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/payment/transactions/:no", Handler: wrap("payment:transaction:list", TransactionGetHandler(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/payment/transactions/:no/refund", Handler: wrap("payment:transaction:refund", TransactionRefundHandler(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/payment/transactions/:no/simulate-pay", Handler: wrap("payment:transaction:list", TransactionSimulatePayHandler(svcCtx))},

		// 退款管理
		{Method: http.MethodGet, Path: "/api/v1/payment/refunds", Handler: wrap("payment:refund:list", RefundListHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/payment/refunds/:id/approve", Handler: wrap("payment:refund:approve", RefundApproveHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/payment/refunds/:id/reject", Handler: wrap("payment:refund:reject", RefundRejectHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/payment/refunds/:id/execute", Handler: wrap("payment:refund:execute", RefundExecuteHandler(svcCtx))},

		// 结算管理
		{Method: http.MethodGet, Path: "/api/v1/payment/settlements", Handler: wrap("payment:settlement:list", SettlementListHandler(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/payment/settlements", Handler: wrap("payment:settlement:add", SettlementCreateHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/payment/settlements/:id/execute", Handler: wrap("payment:settlement:execute", SettlementExecuteHandler(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/payment/settlements/:id/details", Handler: wrap("payment:settlement:list", SettlementDetailsHandler(svcCtx))},

		// 发票管理
		{Method: http.MethodGet, Path: "/api/v1/payment/invoices", Handler: wrap("payment:invoice:list", InvoiceListHandler(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/payment/invoices", Handler: wrap("payment:invoice:add", InvoiceCreateHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/payment/invoices/:id/issue", Handler: wrap("payment:invoice:issue", InvoiceIssueHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/payment/invoices/:id/red-flush", Handler: wrap("payment:invoice:red-flush", InvoiceRedFlushHandler(svcCtx))},

		// 对账管理
		{Method: http.MethodGet, Path: "/api/v1/payment/reconciliations", Handler: wrap("payment:reconciliation:list", ReconciliationListHandler(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/payment/reconciliations", Handler: wrap("payment:reconciliation:add", ReconciliationCreateHandler(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/payment/reconciliations/:id/download", Handler: wrap("payment:reconciliation:download", ReconciliationDownloadHandler(svcCtx))},
	})
}

func PayNotifyHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		channel := r.PathValue("channel")
		if channel == "" {
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			if len(parts) > 0 {
				channel = parts[len(parts)-1]
			}
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("fail"))
			return
		}
		p, err := svcCtx.PaymentManager.Get(channel)
		if err != nil {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("fail"))
			return
		}
		result, err := p.ParseNotify(r.Context(), body)
		if err != nil {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("fail"))
			return
		}
		_ = payment.NewTransactionLogic(r.Context(), svcCtx).ApplyNotify(result, string(body))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("success"))
	}
}

func InternalPayCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackRequest(r) {
			writeResponse(w, nil, logic.NewLogicError(403, "forbidden"))
			return
		}
		var req types.InternalCreatePayReq
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		resp, err := payment.NewTransactionLogic(r.Context(), svcCtx).CreateFromInternal(&req)
		writeResponse(w, resp, err)
	}
}

func InternalPayQueryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackRequest(r) {
			writeResponse(w, nil, logic.NewLogicError(403, "forbidden"))
			return
		}
		var req types.InternalQueryPayReq
		if err := httpx.ParseForm(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		resp, err := payment.NewTransactionLogic(r.Context(), svcCtx).QueryAndRefresh(&req)
		writeResponse(w, resp, err)
	}
}

func isLoopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// ==================== Channel ====================

func ChannelListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayChannelListReq
		if err := httpx.ParseForm(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewChannelLogic(r.Context(), svcCtx)
		resp, err := l.List(&req)
		writeResponse(w, resp, err)
	}
}

func ChannelCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayChannelCreateReq
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewChannelLogic(r.Context(), svcCtx)
		resp, err := l.Create(&req)
		writeResponse(w, resp, err)
	}
}

func ChannelUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayChannelUpdateReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewChannelLogic(r.Context(), svcCtx)
		resp, err := l.Update(&req)
		writeResponse(w, resp, err)
	}
}

func ChannelDeleteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.IDReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewChannelLogic(r.Context(), svcCtx)
		resp, err := l.Delete(req.ID)
		writeResponse(w, resp, err)
	}
}

func ChannelStatusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayChannelStatusReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewChannelLogic(r.Context(), svcCtx)
		resp, err := l.UpdateStatus(&req)
		writeResponse(w, resp, err)
	}
}

// ==================== Transaction ====================

func TransactionListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayTransactionListReq
		if err := httpx.ParseForm(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if appID := requestAppID(r); appID != "" {
			req.AppID = appID
		}
		l := payment.NewTransactionLogic(r.Context(), svcCtx)
		resp, err := l.List(&req)
		writeResponse(w, resp, err)
	}
}

func TransactionGetHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayTransactionNoReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewTransactionLogic(r.Context(), svcCtx)
		resp, err := l.GetByNo(req.No)
		writeResponse(w, resp, err)
	}
}

func TransactionRefundHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayTransactionRefundReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewTransactionLogic(r.Context(), svcCtx)
		resp, err := l.Refund(&req)
		writeResponse(w, resp, err)
	}
}

func TransactionSimulatePayHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayTransactionNoReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewTransactionLogic(r.Context(), svcCtx)
		err := l.SimulatePaymentSuccess(req.No)
		writeResponse(w, nil, err)
	}
}

// ==================== Refund ====================

func RefundListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayRefundListReq
		if err := httpx.ParseForm(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewRefundLogic(r.Context(), svcCtx)
		resp, err := l.List(&req)
		writeResponse(w, resp, err)
	}
}

func RefundApproveHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayRefundActionReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewRefundLogic(r.Context(), svcCtx)
		resp, err := l.Approve(req.ID)
		writeResponse(w, resp, err)
	}
}

func RefundRejectHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayRefundActionReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewRefundLogic(r.Context(), svcCtx)
		resp, err := l.Reject(req.ID)
		writeResponse(w, resp, err)
	}
}

func RefundExecuteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayRefundActionReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewRefundLogic(r.Context(), svcCtx)
		resp, err := l.Execute(req.ID)
		writeResponse(w, resp, err)
	}
}

// ==================== Settlement ====================

func SettlementListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PaySettlementListReq
		if err := httpx.ParseForm(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewSettlementLogic(r.Context(), svcCtx)
		resp, err := l.List(&req)
		writeResponse(w, resp, err)
	}
}

func SettlementCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PaySettlementCreateReq
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewSettlementLogic(r.Context(), svcCtx)
		resp, err := l.Create(&req)
		writeResponse(w, resp, err)
	}
}

func SettlementExecuteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.IDReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewSettlementLogic(r.Context(), svcCtx)
		resp, err := l.Execute(req.ID)
		writeResponse(w, resp, err)
	}
}

func SettlementDetailsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.IDReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewSettlementLogic(r.Context(), svcCtx)
		resp, err := l.Details(req.ID)
		writeResponse(w, resp, err)
	}
}

// ==================== Invoice ====================

func InvoiceListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayInvoiceListReq
		if err := httpx.ParseForm(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewInvoiceLogic(r.Context(), svcCtx)
		resp, err := l.List(&req)
		writeResponse(w, resp, err)
	}
}

func InvoiceCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayInvoiceCreateReq
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewInvoiceLogic(r.Context(), svcCtx)
		resp, err := l.Create(&req)
		writeResponse(w, resp, err)
	}
}

func InvoiceIssueHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.IDReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewInvoiceLogic(r.Context(), svcCtx)
		resp, err := l.Issue(req.ID)
		writeResponse(w, resp, err)
	}
}

func InvoiceRedFlushHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.IDReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewInvoiceLogic(r.Context(), svcCtx)
		resp, err := l.RedFlush(req.ID)
		writeResponse(w, resp, err)
	}
}

// ==================== Reconciliation ====================

func ReconciliationListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayReconciliationListReq
		if err := httpx.ParseForm(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewReconciliationLogic(r.Context(), svcCtx)
		resp, err := l.List(&req)
		writeResponse(w, resp, err)
	}
}

func ReconciliationCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PayReconciliationCreateReq
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewReconciliationLogic(r.Context(), svcCtx)
		resp, err := l.Create(&req)
		writeResponse(w, resp, err)
	}
}

func ReconciliationDownloadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.IDReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := payment.NewReconciliationLogic(r.Context(), svcCtx)
		filename, data, err := l.Download(req.ID)
		if err != nil {
			writeResponse(w, nil, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename="+filename)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}
