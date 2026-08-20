package medialogic

import (
	"log"
	"strings"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/config"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	pkgmedia "github.com/jishijipu/jishijipu-admin/admin-api/pkg/media"
	"gorm.io/gorm"
)

// HandlePaymentSuccess 支付成功：扣量判定 → 未扣量则按渠道回传
func HandlePaymentSuccess(db *gorm.DB, cfg config.Config, t *model.PayTransaction) {
	if t == nil || t.MediaLinkID <= 0 || strings.TrimSpace(t.MediaUid) == "" {
		return
	}
	mediaUID := strings.TrimSpace(t.MediaUid)

	var link model.MediaLink
	if err := db.Preload("Company").Preload("Template").First(&link, t.MediaLinkID).Error; err != nil {
		log.Printf("[media-callback] 未找到链接 mediaLinkId=%d err=%v", t.MediaLinkID, err)
		return
	}
	if link.Company == nil || link.Company.MediaName == "" {
		log.Printf("[media-callback] 链接缺少 media_name mediaLinkId=%d", t.MediaLinkID)
		return
	}
	platform := strings.ToLower(strings.TrimSpace(link.Company.MediaName))

	result, err := InsertMediaCallback(db, t.MediaLinkID, t.ID, t.OrderNo)
	if err != nil {
		log.Printf("[media-callback] 扣量判定失败 order=%s err=%v", t.OrderNo, err)
		return
	}
	log.Printf("[media-callback] 判定 order=%s platform=%s deducted=%v round=%d step=%d",
		t.OrderNo, platform, result.IsDeducted, result.RoundNumber, result.StepNumber)

	if result.IsDeducted {
		return
	}

	amountYuan := t.Amount
	keys := pkgmedia.Keys{AoAdvertKey: cfg.Media.AoAdvertKey, BaiduOcpcToken: cfg.Media.BaiduOcpcToken}

	go func() {
		if err := pkgmedia.SendPaySuccess(platform, pkgmedia.PaySuccessParams{
			MediaUID:    mediaUID,
			AmountYuan:  amountYuan,
			OrderNo:     t.OrderNo,
			TemplateURL: "",
			ShortLink:   link.ShortLink,
			Keys:        keys,
		}, link); err != nil {
			log.Printf("[media-callback] 回传失败 platform=%s order=%s err=%v", platform, t.OrderNo, err)
		}
	}()
}
