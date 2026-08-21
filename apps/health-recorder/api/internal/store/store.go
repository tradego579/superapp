package store

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/lumen/superapp-health-recorder/internal/model"
)

var idSeq atomic.Uint64

func newID(prefix string) string {
	n := idSeq.Add(1)
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli(), n)
}

type Store interface {
	ListMetrics() []model.MetricType
	// StartScan 创建检测记录；userID > 0 表示登录用户（同时写 user_id），
	// 0 表示游客（行为与之前完全一致，只按 guest_id 归属）。
	StartScan(guestID string, userID int64) (model.Scan, error)
	// GetScan 查询单条；userID > 0 时要求记录归属该用户（防越权看别人的报告），
	// 0（游客）时维持原行为：只按 id 查，不加 guest_id 过滤。
	GetScan(id string, userID int64) (model.Scan, bool)
	// ListScans 历史列表；userID > 0 时按 user_id 过滤，否则按 guest_id 过滤。
	ListScans(guestID string, userID int64, limit int) []model.Scan
	// BindGuest 登录成功后把该游客的存量记录绑定到账号（只绑还没归属的数据，
	// 不抢别的账号已绑定的记录）。
	BindGuest(guestID string, userID int64) error
}

var ErrNotFound = errString("not found")

type errString string

func (e errString) Error() string { return string(e) }

const ScanDurationSec = 8
