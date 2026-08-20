package types

import "time"

// Common response wrapper is defined in common/types/common.go

// ==================== Auth ====================

type LoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResp struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
	User      UserInfo  `json:"user"`
}

type ProfileResp struct {
	User        UserInfo    `json:"user"`
	Menus       []MenuTree  `json:"menus"`
	Permissions []string    `json:"permissions"`
	Roles       []RoleBrief `json:"roles"`
	// AppScopes 当前用户可管理的 app_id 列表，"*" 表示不限（P3，见根目录
	// docs/开发任务清单.md）。这是新加的字段，admin-ui 目前没有用它做任何
	// 权限拦截——先把数据传到前端，界面上的"App 切换/筛选"怎么做是下一步。
	AppScopes []string `json:"appScopes"`
}

type ChangePasswordReq struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

// ==================== User ====================

type UserInfo struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar"`
	Status    int       `json:"status"`
	Roles     []string  `json:"roles,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type UserListReq struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=10"`
	Keyword  string `form:"keyword,optional"`
	Status   *int   `form:"status,optional"`
}

type UserListResp struct {
	List  []UserInfo `json:"list"`
	Total int64      `json:"total"`
}

type UserCreateReq struct {
	Username string  `json:"username"`
	Password string  `json:"password"`
	Phone    string  `json:"phone,optional"`
	Email    string  `json:"email,optional"`
	Nickname string  `json:"nickname,optional"`
	Status   int     `json:"status,default=1"`
	RoleIDs  []int64 `json:"roleIds,optional"`
}

type UserUpdateReq struct {
	ID       int64   `path:"id"`
	Phone    string  `json:"phone,optional"`
	Email    string  `json:"email,optional"`
	Nickname string  `json:"nickname,optional"`
	Status   *int    `json:"status,optional"`
	RoleIDs  []int64 `json:"roleIds,optional"`
}

type UserStatusReq struct {
	ID     int64 `path:"id"`
	Status int   `json:"status"`
}

type ResetPasswordReq struct {
	ID       int64  `path:"id"`
	Password string `json:"password"`
}

type AssignUserRolesReq struct {
	ID      int64   `path:"id"`
	RoleIDs []int64 `json:"roleIds"`
}

// ==================== Role ====================

type RoleBrief struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type RoleInfo struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Code          string    `json:"code"`
	Status        int       `json:"status"`
	Sort          int       `json:"sort"`
	Memo          string    `json:"memo"`
	MenuIDs       []int64   `json:"menuIds,omitempty"`
	PermissionIDs []int64   `json:"permissionIds,omitempty"`
	AppIDs        []string  `json:"appIds,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
}

type RoleListReq struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=10"`
	Keyword  string `form:"keyword,optional"`
	Status   *int   `form:"status,optional"`
}

type RoleListResp struct {
	List  []RoleInfo `json:"list"`
	Total int64      `json:"total"`
}

type RoleCreateReq struct {
	Name   string `json:"name"`
	Code   string `json:"code"`
	Status int    `json:"status,default=1"`
	Sort   int    `json:"sort,default=0"`
	Memo   string `json:"memo,optional"`
}

type RoleUpdateReq struct {
	ID     int64  `path:"id"`
	Name   string `json:"name,optional"`
	Code   string `json:"code,optional"`
	Status int    `json:"status,optional"`
	Sort   int    `json:"sort,optional"`
	Memo   string `json:"memo,optional"`
}

type AssignRoleMenusReq struct {
	ID      int64   `path:"id"`
	MenuIDs []int64 `json:"menuIds"`
}

type AssignRolePermissionsReq struct {
	ID            int64   `path:"id"`
	PermissionIDs []int64 `json:"permissionIds"`
}

type AssignRoleAppsReq struct {
	ID     int64    `path:"id"`
	AppIDs []string `json:"appIds"`
}

// ==================== Menu ====================

type MenuTree struct {
	ID        int64      `json:"id"`
	ParentID  int64      `json:"parentId"`
	Name      string     `json:"name"`
	Title     string     `json:"title"`
	Path      string     `json:"path"`
	Component string     `json:"component"`
	Icon      string     `json:"icon"`
	Type      int        `json:"type"`
	Sort      int        `json:"sort"`
	Visible   int        `json:"visible"`
	Status    int        `json:"status"`
	Perms     string     `json:"perms"`
	Children  []MenuTree `json:"children,omitempty"`
}

type MenuCreateReq struct {
	ParentID  int64  `json:"parentId,default=0"`
	Name      string `json:"name"`
	Title     string `json:"title"`
	Path      string `json:"path,optional"`
	Component string `json:"component,optional"`
	Icon      string `json:"icon,optional"`
	Type      int    `json:"type,default=1"`
	Sort      int    `json:"sort,default=0"`
	Visible   int    `json:"visible,default=1"`
	Status    int    `json:"status,default=1"`
	Perms     string `json:"perms,optional"`
}

type MenuUpdateReq struct {
	ID        int64  `path:"id"`
	ParentID  int64  `json:"parentId,optional"`
	Name      string `json:"name,optional"`
	Title     string `json:"title,optional"`
	Path      string `json:"path,optional"`
	Component string `json:"component,optional"`
	Icon      string `json:"icon,optional"`
	Type      int    `json:"type,optional"`
	Sort      int    `json:"sort,optional"`
	Visible   int    `json:"visible,optional"`
	Status    int    `json:"status,optional"`
	Perms     string `json:"perms,optional"`
}

// ==================== Permission ====================

type PermissionInfo struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Resource  string    `json:"resource"`
	Method    string    `json:"method"`
	Type      int       `json:"type"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type PermissionListReq struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=10"`
	Keyword  string `form:"keyword,optional"`
	Type     *int   `form:"type,optional"`
}

type PermissionListResp struct {
	List  []PermissionInfo `json:"list"`
	Total int64            `json:"total"`
}

type PermissionCreateReq struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	Resource string `json:"resource,optional"`
	Method   string `json:"method,optional"`
	Type     int    `json:"type,default=2"`
	Status   int    `json:"status,default=1"`
}

type PermissionUpdateReq struct {
	ID       int64  `path:"id"`
	Name     string `json:"name,optional"`
	Code     string `json:"code,optional"`
	Resource string `json:"resource,optional"`
	Method   string `json:"method,optional"`
	Type     int    `json:"type,optional"`
	Status   int    `json:"status,optional"`
}

// ==================== Common ID ====================

type IDReq struct {
	ID int64 `path:"id"`
}

type EmptyResp struct{}

// ==================== Payment Channel ====================

type PayChannelInfo struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	ChannelType string    `json:"channelType"`
	Config      string    `json:"config"`
	FeeRate     float64   `json:"feeRate"`
	Status      int       `json:"status"`
	Sort        int       `json:"sort"`
	CreatedAt   time.Time `json:"createdAt"`
}

type PayChannelListReq struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=10"`
	Keyword  string `form:"keyword,optional"`
	Status   *int   `form:"status,optional"`
}

type PayChannelListResp struct {
	List  []PayChannelInfo `json:"list"`
	Total int64            `json:"total"`
}

type PayChannelCreateReq struct {
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	ChannelType string  `json:"channelType,optional"`
	Config      string  `json:"config,optional"`
	FeeRate     float64 `json:"feeRate,default=0"`
	Status      int     `json:"status,default=1"`
	Sort        int     `json:"sort,default=0"`
}

type PayChannelUpdateReq struct {
	ID          int64   `path:"id"`
	Name        string  `json:"name,optional"`
	Code        string  `json:"code,optional"`
	ChannelType string  `json:"channelType,optional"`
	Config      string  `json:"config,optional"`
	FeeRate     float64 `json:"feeRate,optional"`
	Sort        int     `json:"sort,optional"`
}

type PayChannelStatusReq struct {
	ID     int64 `path:"id"`
	Status int   `json:"status"`
}

// ==================== Payment Transaction ====================

type PayTransactionInfo struct {
	ID            int64      `json:"id"`
	TransactionNo string     `json:"transactionNo"`
	ChannelID     int64      `json:"channelId"`
	ChannelName   string     `json:"channelName"`
	ChannelCode   string     `json:"channelCode"`
	OrderNo       string     `json:"orderNo"`
	UserID        int64      `json:"userId"`
	Amount        float64    `json:"amount"`
	FeeAmount     float64    `json:"feeAmount"`
	Currency      string     `json:"currency"`
	PaymentMethod string     `json:"paymentMethod"`
	ThirdPartyNo  string     `json:"thirdPartyNo"`
	Status        string     `json:"status"`
	PaidAt        *time.Time `json:"paidAt"`
	CreatedAt     time.Time  `json:"createdAt"`
}

type PayTransactionListReq struct {
	Page          int    `form:"page,default=1"`
	PageSize      int    `form:"page_size,default=10"`
	OrderNo       string `form:"orderNo,optional"`
	TransactionNo string `form:"transactionNo,optional"`
	Status        string `form:"status,optional"`
	ChannelID     *int64 `form:"channelId,optional"`
	AppID         string `form:"appId,optional"`
}

type PayTransactionListResp struct {
	List  []PayTransactionInfo `json:"list"`
	Total int64                `json:"total"`
}

type PayTransactionRefundReq struct {
	TransactionNo string  `path:"no"`
	Amount        float64 `json:"amount"`
	Reason        string  `json:"reason,optional"`
}

type PayTransactionNoReq struct {
	No string `path:"no"`
}

type InternalCreatePayReq struct {
	Channel     string  `json:"channel"`
	OrderNo     string  `json:"orderNo"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description,optional"`
	NotifyURL   string  `json:"notifyURL,optional"`
	AppID       string  `json:"appId,optional"`
	UserID      int64   `json:"userId,optional"`
	MediaLinkID int64   `json:"mediaLinkId,optional"`
	MediaUid    string  `json:"mediaUid,optional"`
}

type InternalCreatePayResp struct {
	TransactionNo string  `json:"transactionNo"`
	OrderNo       string  `json:"orderNo"`
	PayURL        string  `json:"payURL"`
	Status        string  `json:"status"`
	Amount        float64 `json:"amount"`
}

type InternalQueryPayReq struct {
	OrderNo       string `form:"orderNo,optional"`
	TransactionNo string `form:"transactionNo,optional"`
}

type InternalQueryPayResp struct {
	TransactionNo string `json:"transactionNo"`
	OrderNo       string `json:"orderNo"`
	Status        string `json:"status"`
	ThirdPartyNo  string `json:"thirdPartyNo"`
	Amount        float64 `json:"amount"`
	PaidAt        string  `json:"paidAt,omitempty"`
}

// ==================== Payment Refund ====================

type PayRefundInfo struct {
	ID            int64      `json:"id"`
	RefundNo      string     `json:"refundNo"`
	TransactionNo string     `json:"transactionNo"`
	OrderNo       string     `json:"orderNo"`
	Amount        float64    `json:"amount"`
	Reason        string     `json:"reason"`
	Status        string     `json:"status"`
	OperatorID    int64      `json:"operatorId"`
	ApprovedAt    *time.Time `json:"approvedAt"`
	CompletedAt   *time.Time `json:"completedAt"`
	CreatedAt     time.Time  `json:"createdAt"`
}

type PayRefundListReq struct {
	Page          int    `form:"page,default=1"`
	PageSize      int    `form:"page_size,default=10"`
	TransactionNo string `form:"transactionNo,optional"`
	Status        string `form:"status,optional"`
}

type PayRefundListResp struct {
	List  []PayRefundInfo `json:"list"`
	Total int64           `json:"total"`
}

type PayRefundActionReq struct {
	ID int64 `path:"id"`
}

// ==================== Payment Settlement ====================

type PaySettlementInfo struct {
	ID          int64      `json:"id"`
	BatchNo     string     `json:"batchNo"`
	TotalAmount float64    `json:"totalAmount"`
	TotalCount  int        `json:"totalCount"`
	Status      string     `json:"status"`
	SettledAt   *time.Time `json:"settledAt"`
	CreatedAt   time.Time  `json:"createdAt"`
}

type PaySettlementListReq struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=10"`
	BatchNo  string `form:"batchNo,optional"`
	Status   string `form:"status,optional"`
}

type PaySettlementListResp struct {
	List  []PaySettlementInfo `json:"list"`
	Total int64               `json:"total"`
}

type PaySettlementCreateReq struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type PaySettlementDetailInfo struct {
	ID            int64     `json:"id"`
	SettlementID  int64     `json:"settlementId"`
	TransactionNo string    `json:"transactionNo"`
	MerchantID    int64     `json:"merchantId"`
	Amount        float64   `json:"amount"`
	Fee           float64   `json:"fee"`
	Tax           float64   `json:"tax"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"createdAt"`
}

type PaySettlementDetailsResp struct {
	Details []PaySettlementDetailInfo `json:"details"`
	Total   int64                     `json:"total"`
}

// ==================== Payment Invoice ====================

type PayInvoiceInfo struct {
	ID        int64      `json:"id"`
	InvoiceNo string     `json:"invoiceNo"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	TaxNo     string     `json:"taxNo"`
	Amount    float64    `json:"amount"`
	Email     string     `json:"email"`
	OrderNo   string     `json:"orderNo"`
	Status    string     `json:"status"`
	PDFURL    string     `json:"pdfUrl"`
	IssuedAt  *time.Time `json:"issuedAt"`
	CreatedAt time.Time  `json:"createdAt"`
}

type PayInvoiceListReq struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=10"`
	Title    string `form:"title,optional"`
	Status   string `form:"status,optional"`
}

type PayInvoiceListResp struct {
	List  []PayInvoiceInfo `json:"list"`
	Total int64            `json:"total"`
}

type PayInvoiceCreateReq struct {
	Type    string  `json:"type"`
	Title   string  `json:"title"`
	TaxNo   string  `json:"taxNo,optional"`
	Amount  float64 `json:"amount"`
	Email   string  `json:"email,optional"`
	OrderNo string  `json:"orderNo,optional"`
}

// ==================== Payment Reconciliation ====================

type PayReconciliationInfo struct {
	ID             int64     `json:"id"`
	ChannelID      int64     `json:"channelId"`
	ChannelName    string    `json:"channelName"`
	ReconcileDate  string    `json:"reconcileDate"`
	TotalCount     int       `json:"totalCount"`
	TotalAmount    float64   `json:"totalAmount"`
	MatchedCount   int       `json:"matchedCount"`
	UnmatchedCount int       `json:"unmatchedCount"`
	Status         string    `json:"status"`
	FileURL        string    `json:"fileUrl"`
	CreatedAt      time.Time `json:"createdAt"`
}

type PayReconciliationListReq struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=10"`
	Status   string `form:"status,optional"`
}

type PayReconciliationListResp struct {
	List  []PayReconciliationInfo `json:"list"`
	Total int64                   `json:"total"`
}

type PayReconciliationCreateReq struct {
	ChannelID     int64  `json:"channelId"`
	ReconcileDate string `json:"reconcileDate"`
}
