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
	CreateWish(guestID, incenseID, content, scene string) (model.Wish, error)
	ListWishes(guestID string, limit int) []model.Wish
	StartBurn(guestID, incenseID, wishID string) (model.BurnSession, error)
	GetSession(id string) (model.BurnSession, bool)
}

var ErrNotFound = errString("not found")

type errString string

func (e errString) Error() string { return string(e) }
