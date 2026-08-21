package store

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sync/atomic"
	"time"

	"github.com/lumen/superapp-spin-decide/internal/model"
)

var idSeq atomic.Uint64

func newID(prefix string) string {
	n := idSeq.Add(1)
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli(), n)
}

type Store interface {
	// ListWheels 转盘列表；userID > 0 时自建盘按 user_id 过滤，否则按 guest_id 过滤
	// （内置盘两种身份都可见）。
	ListWheels(guestID string, userID int64) []model.Wheel
	GetWheel(id string) (model.Wheel, bool)
	SaveWheel(w model.Wheel) (model.Wheel, error)
	// Play 玩一次并落一条记录；userID > 0 表示登录用户（同时写 user_id），
	// 0 表示游客（行为与之前完全一致，只按 guest_id 归属）。
	Play(guestID string, userID int64, wheelID, tool string, extra map[string]interface{}) (model.Record, error)
	// ListRecords 历史列表；userID > 0 时按 user_id 过滤，否则按 guest_id 过滤。
	ListRecords(guestID string, userID int64, limit int) []model.Record
	// BindGuest 登录成功后把该游客的存量数据绑定到账号（只绑还没归属的数据，
	// 不抢别的账号已绑定的记录）。
	BindGuest(guestID string, userID int64) error
}

func parseItems(raw string) []string {
	var items []string
	_ = json.Unmarshal([]byte(raw), &items)
	return items
}

func pick(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return items[rand.Intn(len(items))]
}

func playResult(tool string, wheel model.Wheel, extra map[string]interface{}) (name, result string) {
	switch tool {
	case "dice":
		return "掷骰子", fmt.Sprintf("%d 点", 1+rand.Intn(6))
	case "coin":
		if rand.Intn(2) == 0 {
			return "抛硬币", "正面"
		}
		return "抛硬币", "反面"
	case "number":
		minV, maxV := 1, 100
		if extra != nil {
			if v, ok := extra["min"].(float64); ok {
				minV = int(v)
			}
			if v, ok := extra["max"].(float64); ok {
				maxV = int(v)
			}
		}
		if maxV < minV {
			minV, maxV = maxV, minV
		}
		return "随机数", fmt.Sprintf("%d", minV+rand.Intn(maxV-minV+1))
	case "bomb":
		return "不要点炸弹", fmt.Sprintf("%d", 1+rand.Intn(9))
	case "finger":
		dirs := []string{"上", "右", "下", "左"}
		return "指尖轮盘", dirs[rand.Intn(len(dirs))]
	default:
		items := parseItems(wheel.Items)
		return wheel.Name, pick(items)
	}
}

func defaultWheels(appID string) []model.Wheel {
	colors := `["#ff6b6b","#feca57","#48dbfb","#1dd1a1","#5f27cd","#ff9ff3","#54a0ff","#00d2d3"]`
	return []model.Wheel{
		{ID: "eat", AppID: appID, Name: "今晚吃什么", Items: `["火锅","烧烤","米饭套餐","面条","沙拉","外卖","自己煮","吃水果"]`, Colors: colors, Builtin: 1, Status: 1, Sort: 1},
		{ID: "truth", AppID: appID, Name: "真心话大冒险", Items: `["真心话","大冒险","再转一次","喝水一杯","唱首歌","学猫叫"]`, Colors: colors, Builtin: 1, Status: 1, Sort: 2},
		{ID: "chore", AppID: appID, Name: "谁来做家务", Items: `["我来","你来","石头剪刀布","明天再说","一起做","外包"]`, Colors: colors, Builtin: 1, Status: 1, Sort: 3},
		{ID: "weekend", AppID: appID, Name: "周末去哪", Items: `["公园散步","看电影","逛街","在家躺平","爬山","探店"]`, Colors: colors, Builtin: 1, Status: 1, Sort: 4},
	}
}
