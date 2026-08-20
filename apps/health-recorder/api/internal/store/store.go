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
	StartScan(guestID string) (model.Scan, error)
	GetScan(id string) (model.Scan, bool)
	ListScans(guestID string, limit int) []model.Scan
}

var ErrNotFound = errString("not found")

type errString string

func (e errString) Error() string { return string(e) }

const ScanDurationSec = 8
