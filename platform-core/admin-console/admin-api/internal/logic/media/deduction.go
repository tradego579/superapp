package medialogic

import (
	"fmt"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 每轮 20 步；扣量比例 → 该轮内需要「扣掉不回传」的步号（对齐 tnXea4 qv_deduction_step_map）
var deductionStepMap = map[int][]int{
	0:   {},
	5:   {10},
	10:  {10, 20},
	15:  {7, 13, 20},
	20:  {5, 10, 15, 20},
	25:  {4, 8, 12, 16, 20},
	30:  {3, 7, 10, 13, 17, 20},
	35:  {3, 6, 9, 11, 14, 17, 20},
	40:  {3, 5, 8, 10, 13, 15, 18, 20},
	45:  {2, 4, 7, 9, 11, 13, 16, 18, 20},
	50:  {2, 4, 6, 8, 10, 12, 14, 16, 18, 20},
	55:  {2, 4, 5, 7, 9, 11, 13, 15, 16, 18, 20},
	60:  {2, 3, 5, 7, 8, 10, 12, 13, 15, 17, 18, 20},
	65:  {2, 3, 5, 6, 8, 9, 11, 12, 14, 15, 17, 18, 20},
	70:  {1, 3, 4, 6, 7, 9, 10, 12, 13, 15, 16, 18, 19, 20},
	75:  {1, 3, 4, 5, 7, 8, 9, 11, 12, 13, 15, 16, 17, 19, 20},
	80:  {1, 2, 4, 5, 6, 8, 9, 10, 12, 13, 14, 16, 17, 18, 20},
	85:  {1, 2, 3, 5, 6, 7, 8, 10, 11, 12, 13, 15, 16, 17, 18, 20},
	90:  {1, 2, 3, 4, 6, 7, 8, 9, 11, 12, 13, 14, 16, 17, 18, 19, 20},
	95:  {1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20},
	100: {1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20},
}

const stepsPerRound = 20

// ShouldDeduct 按比例与步号判定是否扣量（不回传平台）
func ShouldDeduct(ratio, step int) bool {
	steps, ok := deductionStepMap[ratio]
	if !ok {
		return false
	}
	for _, s := range steps {
		if s == step {
			return true
		}
	}
	return false
}

// InsertResult 扣量判定结果
type InsertResult struct {
	CallbackID  int64
	RoundNumber int
	StepNumber  int
	IsDeducted  bool
}

// InsertMediaCallback 并发安全地写入回调记录并返回是否扣量
func InsertMediaCallback(db *gorm.DB, mediaLinkID, paymentID int64, orderNo string) (*InsertResult, error) {
	if mediaLinkID <= 0 {
		return nil, fmt.Errorf("media_link_id 无效")
	}
	var out InsertResult
	err := db.Transaction(func(tx *gorm.DB) error {
		var link model.MediaLink
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&link, mediaLinkID).Error; err != nil {
			return err
		}
		var exist model.MediaCallback
		if err := tx.Where("payment_id = ? AND is_invalid = false", paymentID).First(&exist).Error; err == nil {
			out = InsertResult{
				CallbackID: exist.ID, RoundNumber: exist.RoundNumber,
				StepNumber: exist.StepNumber, IsDeducted: exist.IsDeducted,
			}
			return nil
		}

		var count int64
		if err := tx.Model(&model.MediaCallback{}).
			Where("media_link_id = ? AND is_invalid = false", mediaLinkID).
			Count(&count).Error; err != nil {
			return err
		}
		next := count + 1
		round := int((next-1)/stepsPerRound) + 1
		step := int((next-1)%stepsPerRound) + 1
		deducted := ShouldDeduct(link.DeductionRatio, step)
		if link.SkipFirstTen && next <= 10 {
			deducted = false
		}
		row := model.MediaCallback{
			MediaLinkID: mediaLinkID,
			PaymentID:   paymentID,
			OrderNo:     orderNo,
			RoundNumber: round,
			StepNumber:  step,
			IsDeducted:  deducted,
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		out = InsertResult{
			CallbackID: row.ID, RoundNumber: round, StepNumber: step, IsDeducted: deducted,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// AggregateLinkStats 批量统计链接扣量数据
func AggregateLinkStats(db *gorm.DB, linkIDs []int64, skipFirstTen map[int64]bool) map[int64]model.MediaLinkStats {
	out := make(map[int64]model.MediaLinkStats, len(linkIDs))
	if len(linkIDs) == 0 {
		return out
	}
	type row struct {
		MediaLinkID int64
		Total       int64
		Deducted    int64
		LastRound   int
		LastStep    int
	}
	var rows []row
	_ = db.Raw(`
		SELECT media_link_id,
			COUNT(*) FILTER (WHERE is_invalid = false) AS total,
			COUNT(*) FILTER (WHERE is_invalid = false AND is_deducted = true) AS deducted,
			COALESCE(MAX(round_number) FILTER (WHERE is_invalid = false), 0) AS last_round,
			COALESCE(
				(ARRAY_AGG(step_number ORDER BY id DESC) FILTER (WHERE is_invalid = false))[1],
				0
			) AS last_step
		FROM media_callbacks
		WHERE media_link_id IN ?
		GROUP BY media_link_id
	`, linkIDs).Scan(&rows).Error

	for _, r := range rows {
		start := 0
		if skipFirstTen[r.MediaLinkID] {
			start = 10
		}
		effective := r.Total - int64(start)
		ratio := 0.0
		if effective > 0 {
			ratio = float64(r.Deducted) / float64(effective) * 100
		}
		out[r.MediaLinkID] = model.MediaLinkStats{
			CurrentRound:         r.LastRound,
			CurrentStep:          r.LastStep,
			TotalCallbacks:       r.Total,
			DeductedCount:        r.Deducted,
			ValidDeductedCount:   r.Deducted,
			ActualDeductionRatio: ratio,
		}
	}
	return out
}
