package media

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
)

const ua = "SuperApp-MediaBot/1.0"

// Keys 需要配置的渠道密钥
type Keys struct {
	AoAdvertKey    string
	BaiduOcpcToken string
}

// PaySuccessParams 付费成功回传参数
type PaySuccessParams struct {
	MediaUID    string
	AmountYuan  float64
	OrderNo     string
	TemplateURL string
	ShortLink   string
	Keys        Keys
}

var httpClient = &http.Client{Timeout: 8 * time.Second}

func get(rawURL string) error {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", ua)
	res, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("http %d", res.StatusCode)
	}
	return nil
}

func postJSON(rawURL string, body any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, rawURL, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", ua)
	res, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("http %d", res.StatusCode)
	}
	return nil
}

func amountStr(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

// SendPaySuccess 按 media_name 发送付费转化回传
func SendPaySuccess(platform string, p PaySuccessParams, link model.MediaLink) error {
	tpl := p.TemplateURL
	if tpl == "" && link.Template != nil {
		tpl = link.Template.TemplateURL
	}
	switch platform {
	case "bxm":
		return sendBXM(p.MediaUID, 8, 5, amountStr(p.AmountYuan))
	case "tuia":
		return sendAO(p.MediaUID, 3, 0, p.Keys.AoAdvertKey)
	case "ks":
		return sendKS(p.MediaUID, amountStr(p.AmountYuan))
	case "baidu":
		sep := "?"
		if strings.Contains(tpl, "?") {
			sep = "&"
		}
		logid := fmt.Sprintf("%s%scode=%s&bd_vid=%s", tpl, sep, link.ShortLink, p.MediaUID)
		return sendBaidu(logid, amountStr(p.AmountYuan), p.Keys.BaiduOcpcToken)
	case "ocean":
		return sendOcean(p.MediaUID)
	case "jxd":
		return sendJXD(p.MediaUID, 0)
	default:
		return fmt.Errorf("不支持的渠道: %s", platform)
	}
}

// SendClick 点击/曝光回传（仅 bxm / jxd）
func SendClick(platform, mediaUID string) error {
	switch platform {
	case "bxm":
		return sendBXM(mediaUID, 20, 0, "")
	case "jxd":
		return sendJXD(mediaUID, 1)
	default:
		return nil
	}
}

func sendBXM(mediaUID string, mt, conversionType int, payAmount string) error {
	u, _ := url.Parse("https://openlog.hzyuejie.com/inads/s.gif")
	q := u.Query()
	q.Set("mt", strconv.Itoa(mt))
	q.Set("bxmid", mediaUID)
	if mt == 8 {
		q.Set("conversion_type", strconv.Itoa(conversionType))
	}
	if payAmount != "" {
		q.Set("pay_amount", payAmount)
	}
	u.RawQuery = q.Encode()
	return get(u.String())
}

func sendAO(mediaUID string, subType, typ int, advertKey string) error {
	if advertKey == "" {
		return fmt.Errorf("缺少 AO advertKey")
	}
	u, _ := url.Parse("https://activity.tuia.cn/log/effect/v2")
	q := u.Query()
	q.Set("a_oId", mediaUID)
	q.Set("advertKey", advertKey)
	q.Set("subType", strconv.Itoa(subType))
	if subType == 0 && typ > 0 {
		q.Set("type", strconv.Itoa(typ))
	}
	u.RawQuery = q.Encode()
	return get(u.String())
}

func sendKS(callback, payAmount string) error {
	u, _ := url.Parse("http://ad.partner.gifshow.com/track/activate")
	q := u.Query()
	q.Set("event_type", "900")
	q.Set("purchase_amount", payAmount)
	q.Set("event_time", strconv.FormatInt(time.Now().UnixMilli(), 10))
	q.Set("callback", callback)
	u.RawQuery = q.Encode()
	return get(u.String())
}

func sendBaidu(logidURL, payAmount, token string) error {
	if token == "" {
		return fmt.Errorf("缺少百度 OCPC token")
	}
	val, _ := strconv.ParseFloat(payAmount, 64)
	return postJSON("https://ocpc.baidu.com/ocpcapi/api/uploadConvertData", map[string]any{
		"token": token,
		"conversionTypes": []map[string]any{{
			"logidUrl":     logidURL,
			"newType":      3,
			"convertValue": val,
		}},
	})
}

func sendOcean(callback string) error {
	return postJSON("https://analytics.oceanengine.com/api/v2/conversion", map[string]any{
		"event_type": "form",
		"context": map[string]any{
			"ad": map[string]any{"callback": callback},
		},
		"timestamp": time.Now().UnixMilli(),
	})
}

func sendJXD(jlandingid string, exposure int) error {
	u, _ := url.Parse("https://oicount.juxiangdian.cn/v2/action/monitor")
	q := u.Query()
	q.Set("jlandingid", jlandingid)
	q.Set("exposure", strconv.Itoa(exposure))
	u.RawQuery = q.Encode()
	return get(u.String())
}
