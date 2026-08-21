package store

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/lumen/superapp-incense-wish/internal/model"
)

var idSeq atomic.Uint64

func newID(prefix string) string {
	n := idSeq.Add(1)
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli(), n)
}

type Store interface {
	ListTypes() []model.IncenseType
	FindType(id string) (model.IncenseType, bool)
	// CreateWish 创建心愿；userID > 0 表示登录用户（同时写 user_id），
	// 0 表示游客（行为与之前完全一致，只按 guest_id 归属）。
	CreateWish(guestID string, userID int64, incenseID, content, scene string) (model.Wish, error)
	// ListWishes 心愿列表；userID > 0 时按 user_id 过滤，否则按 guest_id 过滤。
	ListWishes(guestID string, userID int64, limit int) []model.Wish
	// StartBurn 开始一柱香；userID 语义同 CreateWish。
	StartBurn(guestID string, userID int64, incenseID, wishID string) (model.BurnSession, error)
	GetSession(id string) (model.BurnSession, bool)
	// BindGuest 登录成功后把该游客的存量记录绑定到账号（只绑还没归属的数据，
	// 不抢别的账号已绑定的记录）。
	BindGuest(guestID string, userID int64) error
}

var ErrNotFound = errString("not found")

type errString string

func (e errString) Error() string { return string(e) }
