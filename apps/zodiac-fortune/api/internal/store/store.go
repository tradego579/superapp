package store

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand"
	"strings"
	"sync/atomic"
	"time"

	"github.com/lumen/superapp-zodiac-fortune/internal/model"
)

var idSeq atomic.Uint64

func newID(prefix string) string {
	n := idSeq.Add(1)
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli(), n)
}

type Store interface {
	ListSigns() []model.Sign
	GetSign(id string) (model.Sign, bool)
	Fortune(signID, date string) (map[string]interface{}, error)
	Match(signA, signB string) (map[string]interface{}, error)
	ListRankings() []map[string]interface{}
	ListQuizzes() []model.Quiz
	GetQuiz(id string) (model.Quiz, bool)
	// SubmitQuiz 提交测试并落一条记录；userID > 0 表示登录用户（同时写 user_id），
	// 0 表示游客（行为与之前完全一致，只按 guest_id 归属）。
	SubmitQuiz(guestID string, userID int64, quizID string, answers []int) (model.Record, map[string]interface{}, error)
	Combo(signID, animalID, blood string) (map[string]interface{}, error)
	ListAnimals() []Animal
	ListBloods() []BloodType
	// SaveRecord 落一条业务记录（match/combo 等）；登录用户在 rec.UserID 里带归属。
	SaveRecord(rec model.Record) error
	// ListRecords 历史列表；userID > 0 时按 user_id 过滤，否则按 guest_id 过滤。
	ListRecords(guestID string, userID int64, limit int) []model.Record
	// BindGuest 登录成功后把该游客的存量记录绑定到账号（只绑还没归属的数据，
	// 不抢别的账号已绑定的记录）。
	BindGuest(guestID string, userID int64) error
}

type errString string

func (e errString) Error() string { return string(e) }

func seeded(parts ...string) *rand.Rand {
	h := fnv.New64a()
	_, _ = h.Write([]byte(strings.Join(parts, "|")))
	return rand.New(rand.NewSource(int64(h.Sum64())))
}

func scoreOf(r *rand.Rand) int {
	return 2 + r.Intn(4) // 2-5
}

func pickStr(r *rand.Rand, list []string) string {
	return list[r.Intn(len(list))]
}

var overallLines = []string{
	"整体运势平稳向上，适合把想做的事往前推一小步。",
	"今天气场偏显眼，注意别把自信用成催促别人。",
	"节奏宜慢不宜急，把一件事做完比开三件事更赚。",
	"贵人运在熟人圈，主动问一句会比自己硬扛有效。",
	"情绪有点起伏，先处理身体和睡眠，判断会更准。",
	"适合整理旧事：文件、关系、未完成的对话。",
}
var loveLines = []string{
	"感情上适合表达，而不是猜测。",
	"单着的人容易遇到有趣对话，别急着下定义。",
	"伴侣需要被看见努力，一句具体的夸奖很有用。",
	"别把冷战当考验，今天适合把话说完。",
	"暧昧对象态度不明时，先把自己的边界说清楚。",
}
var careerLines = []string{
	"工作上适合做计划，不适合临时开大战。",
	"有人会来请教你，这是露脸的机会，也别揽太多。",
	"细节会救命，提交前再看一眼。",
	"沟通成本偏高，书面确认能少很多误会。",
	"灵感来了就记下来，下午执行力更好。",
}
var wealthLines = []string{
	"财运以守为主，大额消费再想一晚。",
	"有小额意外收入的可能，别立刻花掉。",
	"适合谈条件，不适合凭感觉拍板。",
	"和钱有关的文件今天宜核对。",
	"朋友间AA 要讲明白，情面别和账混在一起。",
}
var healthLines = []string{
	"肩颈和睡眠是今天的薄弱点。",
	"少喝冰的，多走动，心情会跟着稳。",
	"别熬夜翻旧账，身体会记账。",
	"适合轻度运动，不适合突然高强度。",
	"喝水、吃饭、按时睡，比任何补品都灵。",
}

func buildFortune(sign model.Sign, date string) map[string]interface{} {
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	r := seeded(sign.ID, date)
	overall, love, career, wealth, health := scoreOf(r), scoreOf(r), scoreOf(r), scoreOf(r), scoreOf(r)
	summary := fmt.Sprintf("%s今日整体 %d 分。%s", sign.Name, overall, pickStr(r, overallLines))
	advice := pickStr(r, []string{
		"把最重要的一件事放到上午。",
		"先处理让你烦的那条消息。",
		"今天适合「完成」而不是「开始」。",
		"对在乎的人主动一点。",
		"给自己留 20 分钟空白。",
	})
	return map[string]interface{}{
		"signId": sign.ID, "signName": sign.Name, "symbol": sign.Symbol, "date": date,
		"overall": overall, "love": love, "career": career, "wealth": wealth, "health": health,
		"summary": summary, "loveText": pickStr(r, loveLines), "careerText": pickStr(r, careerLines),
		"wealthText": pickStr(r, wealthLines), "healthText": pickStr(r, healthLines), "advice": advice,
		"luckyColor": sign.Color, "luckyNumber": sign.LuckyNumber,
	}
}

func elementScore(a, b string) int {
	if a == b {
		return 18
	}
	pair := a + b
	switch pair {
	case "火土", "土火", "风水", "水风":
		return 12
	case "火风", "风火", "土水", "水土":
		return 8
	default:
		return 4
	}
}

func buildMatch(a, b model.Sign) map[string]interface{} {
	r := seeded(a.ID, b.ID)
	base := 58 + elementScore(a.Element, b.Element) + r.Intn(12)
	if a.ID == b.ID {
		base = 72 + r.Intn(10)
	}
	if base > 98 {
		base = 98
	}
	title := "互相欣赏"
	body := fmt.Sprintf("%s与%s能看见彼此不同的优点，相处需要一点翻译。", a.Name, b.Name)
	switch {
	case base >= 88:
		title = "天作之合"
		body = fmt.Sprintf("%s和%s气场很合，容易一见如故。注意别把好感当成已经互相理解。", a.Name, b.Name)
	case base >= 78:
		title = "来电指数高"
		body = fmt.Sprintf("%s的%s遇上%s的%s，话题和节奏都对得上。把期待说出来，会更稳。", a.Element, a.Name, b.Element, b.Name)
	case base >= 68:
		title = "磨合型"
		body = fmt.Sprintf("你们不是一眼就顺，但值得花时间。%s要更直接，%s要更耐心。", a.Name, b.Name)
	default:
		title = "需要翻译器"
		body = fmt.Sprintf("%s和%s的需求不太在一个频道。不是不能在一起，是要明确规则：空间、回应、节奏。", a.Name, b.Name)
	}
	return map[string]interface{}{
		"signA": a, "signB": b, "score": base, "title": title, "body": body,
		"tips": []string{
			a.Name + "需要：" + strings.Split(a.Love, "。")[0] + "。",
			b.Name + "需要：" + strings.Split(b.Love, "。")[0] + "。",
		},
	}
}

func parseQuiz(q model.Quiz) ([]quizQuestion, []quizResult, error) {
	var qs []quizQuestion
	var rs []quizResult
	if err := json.Unmarshal([]byte(q.Questions), &qs); err != nil {
		return nil, nil, err
	}
	if err := json.Unmarshal([]byte(q.Results), &rs); err != nil {
		return nil, nil, err
	}
	return qs, rs, nil
}

func scoreQuiz(q model.Quiz, answers []int) (int, quizResult, error) {
	qs, rs, err := parseQuiz(q)
	if err != nil {
		return 0, quizResult{}, errString("题目损坏")
	}
	if len(answers) != len(qs) {
		return 0, quizResult{}, errString("请答完所有题目")
	}
	total := 0
	for i, ans := range answers {
		opts := qs[i].Options
		if ans < 0 || ans >= len(opts) {
			return 0, quizResult{}, errString("选项无效")
		}
		total += opts[ans].Score
	}
	picked := rs[len(rs)-1]
	for _, r := range rs {
		if total >= r.Min && total <= r.Max {
			picked = r
			break
		}
	}
	return total, picked, nil
}

func buildCombo(sign model.Sign, animal Animal, blood BloodType) map[string]interface{} {
	r := seeded(sign.ID, animal.ID, blood.ID)
	score := 64 + r.Intn(28)
	summary := fmt.Sprintf("你是%s × 生肖%s × %s。星座决定你怎么被看见，生肖决定你怎么扛事，血型决定你怎么消耗能量。",
		sign.Name, animal.Name, blood.Name)
	return map[string]interface{}{
		"sign": sign, "animal": animal, "blood": blood, "score": score,
		"title": fmt.Sprintf("%s%s的%s", animal.Name, sign.Name, blood.Name),
		"summary": summary,
		"layers": []map[string]string{
			{"name": "星座性格", "text": sign.Personality},
			{"name": "生肖底色", "text": animal.Personality},
			{"name": "血型能量", "text": blood.Personality},
			{"name": "恋爱提示", "text": sign.Love},
		},
	}
}

func rankingMaps(list []model.Ranking) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(list))
	for _, r := range list {
		var items []rankItem
		_ = json.Unmarshal([]byte(r.Items), &items)
		out = append(out, map[string]interface{}{
			"id": r.ID, "title": r.Title, "subtitle": r.Subtitle, "items": items, "sort": r.Sort,
		})
	}
	return out
}

func findAnimal(id string) (Animal, bool) {
	for _, a := range defaultAnimals() {
		if a.ID == id {
			return a, true
		}
	}
	return Animal{}, false
}

func findBlood(id string) (BloodType, bool) {
	id = strings.ToUpper(strings.TrimSpace(id))
	for _, b := range defaultBloods() {
		if b.ID == id {
			return b, true
		}
	}
	return BloodType{}, false
}
