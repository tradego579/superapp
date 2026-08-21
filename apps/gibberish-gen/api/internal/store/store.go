package store

import (
	"fmt"
	"math/rand"
	"strings"
	"sync/atomic"
	"time"

	"github.com/lumen/superapp-gibberish-gen/internal/model"
)

var idSeq atomic.Uint64

func newID(prefix string) string {
	n := idSeq.Add(1)
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli(), n)
}

type Store interface {
	ListCategories(kind string) []model.Category
	GetCategory(id string) (model.Category, bool)
	ListTemplates(categoryID string) []model.Template
	// Generate 创建生成记录；userID > 0 表示登录用户（同时写 user_id），
	// 0 表示游客（行为与之前完全一致，只按 guest_id 归属）。
	Generate(guestID string, userID int64, categoryID, topic string) (model.Record, error)
	// ListRecords 历史列表；userID > 0 时按 user_id 过滤，否则按 guest_id 过滤。
	ListRecords(guestID string, userID int64, limit int) []model.Record
	// BindGuest 登录成功后把该游客的存量记录绑定到账号（只绑还没归属的数据，
	// 不抢别的账号已绑定的记录）。
	BindGuest(guestID string, userID int64) error
}

func fill(body, topic string) string {
	if topic == "" {
		topic = "这件事"
	}
	return strings.ReplaceAll(body, "{topic}", topic)
}

func pick(list []model.Template) model.Template {
	return list[rand.Intn(len(list))]
}

func generateText(cat model.Category, tpls []model.Template, topic string) string {
	if len(tpls) == 0 {
		return "暂时没有模板"
	}
	topic = strings.TrimSpace(topic)
	if cat.Kind == "article" {
		n := 4
		if len(tpls) < n {
			n = len(tpls)
		}
		used := rand.Perm(len(tpls))[:n]
		parts := make([]string, 0, n)
		for _, i := range used {
			parts = append(parts, fill(tpls[i].Body, topic))
		}
		return strings.Join(parts, "")
	}
	if cat.ID == "juejuezi" {
		if topic == "" {
			topic = "今天"
		}
		n := 3
		if len(tpls) < n {
			n = len(tpls)
		}
		perm := rand.Perm(len(tpls))[:n]
		parts := make([]string, 0, n)
		for _, i := range perm {
			parts = append(parts, fill(tpls[i].Body, topic))
		}
		return strings.Join(parts, "")
	}
	return fill(pick(tpls).Body, topic)
}

func defaultCategories(appID string) []model.Category {
	return []model.Category{
		{ID: "nonsense", AppID: appID, Name: "胡言乱语", Emoji: "🤪", Kind: "copy", Hint: "聊天尬住就用它", NeedTopic: 0, Sort: 1, Status: 1},
		{ID: "feihua", AppID: appID, Name: "废话文学", Emoji: "💬", Kind: "copy", Hint: "说了等于没说", NeedTopic: 0, Sort: 2, Status: 1},
		{ID: "dark", AppID: appID, Name: "黑化文学", Emoji: "🖤", Kind: "copy", Hint: "人设突然黑化", NeedTopic: 0, Sort: 3, Status: 1},
		{ID: "simp", AppID: appID, Name: "舔狗语录", Emoji: "🐶", Kind: "copy", Hint: "卑微但真情实感", NeedTopic: 0, Sort: 4, Status: 1},
		{ID: "qna", AppID: appID, Name: "问天答地", Emoji: "🌌", Kind: "copy", Hint: "灵魂拷问现场", NeedTopic: 0, Sort: 5, Status: 1},
		{ID: "juejuezi", AppID: appID, Name: "绝绝子", Emoji: "✨", Kind: "copy", Hint: "输入主题，输出绝绝子", NeedTopic: 1, Sort: 6, Status: 1},
		{ID: "comfort", AppID: appID, Name: "安慰鼓励", Emoji: "🤗", Kind: "meme", Hint: "先把人哄好", NeedTopic: 0, Sort: 11, Status: 1},
		{ID: "apology", AppID: appID, Name: "道歉求和", Emoji: "🙏", Kind: "meme", Hint: "低头但不丢人", NeedTopic: 0, Sort: 12, Status: 1},
		{ID: "roast", AppID: appID, Name: "怼人", Emoji: "🔥", Kind: "meme", Hint: "礼貌而不失锋利", NeedTopic: 0, Sort: 13, Status: 1},
		{ID: "essay", AppID: appID, Name: "申论生成器", Emoji: "📝", Kind: "article", Hint: "输入主题，生成长文", NeedTopic: 1, Sort: 21, Status: 1},
		{ID: "jargon", AppID: appID, Name: "互联网黑话", Emoji: "💼", Kind: "article", Hint: "赋能对齐抓手闭环", NeedTopic: 1, Sort: 22, Status: 1},
		{ID: "review", AppID: appID, Name: "检讨书", Emoji: "🙇", Kind: "article", Hint: "深刻认识，下不为例", NeedTopic: 1, Sort: 23, Status: 1},
	}
}

func tpl(id, appID, cat, body string, sort int) model.Template {
	return model.Template{ID: id, AppID: appID, CategoryID: cat, Body: body, Sort: sort, Status: 1}
}

func defaultTemplates(appID string) []model.Template {
	n := 0
	next := func(cat, body string) model.Template {
		n++
		return tpl(fmt.Sprintf("t-%d", n), appID, cat, body, n)
	}
	out := []model.Template{
		next("nonsense", "我不是在回消息，我是在和空气进行深度对齐。"),
		next("nonsense", "刚才那句话我已经说完了，剩下的请自行脑补成名场面。"),
		next("nonsense", "我现在的状态是：人在线，灵魂去开会了。"),
		next("nonsense", "不是我懒得回，是这句话配得上更隆重的沉默。"),
		next("nonsense", "我已经把情绪打包好了，快递显示正在派送，请当面签收。"),
		next("nonsense", "今天的风很适合说一句毫无营养但气场很足的话。"),
		next("nonsense", "我选择相信命运，也选择把命运扔进购物车再看看。"),
		next("nonsense", "这句话没有重点，重点是我发了。"),
		next("feihua", "我回你了，说明我看到了；我看到了，说明你发了；你发了，说明我们还在聊天。"),
		next("feihua", "事情就是这样的，它发生了，所以它存在，存在所以值得被说一遍。"),
		next("feihua", "我不是在重复，我是在用另一种语序确认同一件事。"),
		next("feihua", "你问我在干嘛，我在回你问我在干嘛。"),
		next("feihua", "现在是现在，待会是待会，中间那段叫正在发生。"),
		next("feihua", "我已经把答案放在句子里了，只是句子比较长。"),
		next("feihua", "不是我在说废话，是废话选择了我。"),
		next("feihua", "这件事很简单：简单的事情被说复杂之后，就变成了文学。"),
		next("dark", "别靠近我。靠近了你会发现，温柔只是我暂时没断电。"),
		next("dark", "我不是冷，我只是把热留给不会离开的人。"),
		next("dark", "你看到的笑，是我给世界的缓存；真正的我还在后台加载。"),
		next("dark", "请不要试探底线。底线下面不是深渊，是我本人。"),
		next("dark", "我可以原谅，但不保证下次还认得你。"),
		next("dark", "夜色刚好，适合把旧人设彻底格式化。"),
		next("dark", "我不是变了，我只是把伪装卸下来给你看一眼。"),
		next("dark", "别问我在想什么。想的东西不适合出现在白天。"),
		next("simp", "你回我一个字，我能开心一整天；你已读不回，我也能编出八个理由。"),
		next("simp", "不是我卑微，是你太值得我把自尊暂时寄存在门口。"),
		next("simp", "你说随便，我就真的把菜单背下来再问你一次。"),
		next("simp", "我可以等。等你忙完、睡醒、心情好，以及想起来我还在。"),
		next("simp", "你要是累了就靠一下，我靠着空气也能把姿势摆好。"),
		next("simp", "我不是舔，我是自愿把真心送到货。"),
		next("simp", "你今天心情不好的话，我可以把我的好心情先转给你。"),
		next("simp", "我知道自己有点多余，但多余得还挺真诚。"),
		next("qna", "问：人为什么要回消息？答：因为已读比消失更残忍。"),
		next("qna", "问：今晚吃什么？答：命运。再问：具体一点？答：还是命运，加个蛋。"),
		next("qna", "问：我是谁？答：正在刷手机的那个生物。再问：然后呢？答：继续刷。"),
		next("qna", "问：为什么突然沉默？答：因为下一句还没想好怎么显得很酷。"),
		next("qna", "问：天会塌吗？答：会。但先把这杯奶茶喝完。"),
		next("qna", "问：有没有一种万能回复？答：有。就是「哈哈」。"),
		next("qna", "问：怎样才算会聊天？答：把尬聊聊成行为艺术。"),
		next("qna", "问：我该走了吗？答：身体可以走，对话框请留个位置。"),
		next("juejuezi", "小可爱营业啦🥤 噎死莫拉 今天去体验了{topic}😊😊😊 "),
		next("juejuezi", "不是吧害害害 这{topic}太可了❔❔❔ "),
		next("juejuezi", "救命🆘 我真的哭死 呜呜呜这个{topic}真是yyds‼️‼️‼️ "),
		next("juejuezi", "啊啊啊啊啊啊也是绝绝子鸭 我暴风吸入 路上还看见一个普信男真下头 "),
		next("juejuezi", "不管啦 今天跟集美也是在逃公主的一天🌹 好想谈一场双向奔赴的恋爱呜呜呜"),
		next("juejuezi", "星星月亮和我都要睡啦☀️ 但{topic}先别走 我还没夸完"),
		next("comfort", "没事的，先喝口水。世界很大，但你先把自己安顿好。"),
		next("comfort", "你已经很努力了。今天到这里，也算赢。"),
		next("comfort", "允许自己摆烂五分钟。五分钟后我们再当英雄。"),
		next("comfort", "不是你不行，是这件事今天特别难。你还在，就很好。"),
		next("comfort", "来，虚拟抱一下。不说话也行，我在。"),
		next("comfort", "慢慢来，你又不是快递，不用当日达。"),
		next("apology", "是我不对。这句先放到最前面，细节我可以慢慢补。"),
		next("apology", "我嘴比脑子快，心比借口真。对不起。"),
		next("apology", "气消一点再骂我，我先把态度放到你看得见的地方。"),
		next("apology", "我不解释了。解释不如改，改不如你愿意再给我一次。"),
		next("apology", "对不起让你不舒服了。这事我认，下一步听你的。"),
		next("apology", "我错了。不是策略性认错，是真的想把关系修好。"),
		next("roast", "你这逻辑我看懂了，只是不想配合它演出。"),
		next("roast", "不是我阴阳，是你把直球说得太有喜剧效果。"),
		next("roast", "建议你把这句话再读一遍，读出声音，然后我们都当没发生。"),
		next("roast", "你很会说话，就是内容和自信不太匹配。"),
		next("roast", "我可以回，但回了你可能会需要一个台阶。你要吗？"),
		next("roast", "行吧，你赢了。赢在音量，不在道理。"),
		next("essay", "关于{topic}，必须站在全局高度来认识其重要性。"),
		next("essay", "当前，{topic}既面临难得机遇，也存在不少挑战，必须坚持问题导向。"),
		next("essay", "实践表明，只有把{topic}抓在手上、落到实处，才能形成可感可及的成效。"),
		next("essay", "要坚持系统观念，统筹发展和安全，推动{topic}与各项工作同向发力。"),
		next("essay", "广大干部群众应提高站位、压实责任，以钉钉子精神推进{topic}。"),
		next("essay", "总之，做好{topic}没有捷径，关键在于久久为功、善作善成。"),
		next("jargon", "针对{topic}，我们要拉齐认知，先把颗粒度打细，再沉淀一套可复用的方法论。"),
		next("jargon", "接下来会围绕{topic}做一次闭环：找抓手、对齐资源、跑通最小可行路径。"),
		next("jargon", "本质上，{topic}不是单点问题，而是要做生态位的卡位和心智占领。"),
		next("jargon", "请各业务线owner对{topic}进行拆解，输出可量化的里程碑，避免空转。"),
		next("jargon", "我们不追求大而全，先把{topic}的关键路径打穿，形成可复制的样板间。"),
		next("jargon", "最后同步一下：{topic}要赋能一线，而不是增加协同成本。"),
		next("review", "关于{topic}，我进行了深刻反思。问题的根源在于认识不到位、执行不坚决。"),
		next("review", "我深刻认识到，{topic}不是小事，暴露出我纪律意识淡薄、作风不够严谨。"),
		next("review", "今后我将从思想、行动、习惯三方面整改，确保{topic}同类问题不再发生。"),
		next("review", "请组织和同事监督我。我有决心把这次{topic}变成警钟，而不是过场。"),
		next("review", "检讨至此。态度是认真的，改正是具体的，结果请看后续行动。"),
	}
	return out
}
