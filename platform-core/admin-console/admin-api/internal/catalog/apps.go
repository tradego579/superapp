package catalog

// App 后台可管理的业务 App。运行时以 sys_apps 为准，这里只作内置种子/回退。
type App struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"` // photo | incense | health | spin | gibberish | zodiac | generic
	Tagline string `json:"tagline"`
	H5URL   string `json:"h5Url,omitempty"`
	Status  int    `json:"status,omitempty"`
	Sort    int    `json:"sort,omitempty"`
}

func Builtin() []App {
	return []App{
		{ID: "photo-idphoto", Name: "最美电子证件照", Kind: "photo", Tagline: "证件照生成与会员", H5URL: "http://127.0.0.1:3001/", Status: 1, Sort: 1},
		{ID: "incense-wish", Name: "上柱香许愿助手", Kind: "incense", Tagline: "模拟上香 · 祈福许愿", H5URL: "http://127.0.0.1:3010/", Status: 1, Sort: 2},
		{ID: "health-recorder", Name: "健康记录仪", Kind: "health", Tagline: "扫脸测心率血压", H5URL: "http://127.0.0.1:3020/", Status: 1, Sort: 3},
		{ID: "spin-decide", Name: "大转盘小决定", Kind: "spin", Tagline: "用转盘轻松做决定", H5URL: "http://127.0.0.1:3030/", Status: 1, Sort: 4},
		{ID: "gibberish-gen", Name: "胡言乱语生成器", Kind: "gibberish", Tagline: "语言艺术的天花板", H5URL: "http://127.0.0.1:3040/", Status: 1, Sort: 5},
		{ID: "zodiac-fortune", Name: "星座运势大全", Kind: "zodiac", Tagline: "星座运势和心理测试查询", H5URL: "http://127.0.0.1:3050/", Status: 1, Sort: 6},
	}
}

func All() []App {
	return Builtin()
}

func IsBuiltin(id string) bool {
	for _, a := range Builtin() {
		if a.ID == id {
			return true
		}
	}
	return false
}

func FilterByScopes(all []App, scopes []string) []App {
	if len(all) == 0 {
		all = Builtin()
	}
	if len(scopes) == 0 {
		return all
	}
	for _, s := range scopes {
		if s == "*" {
			return all
		}
	}
	allow := map[string]struct{}{}
	for _, s := range scopes {
		allow[s] = struct{}{}
	}
	out := make([]App, 0, len(all))
	for _, a := range all {
		if _, ok := allow[a.ID]; ok {
			out = append(out, a)
		}
	}
	return out
}

func KindOf(appID string) string {
	for _, a := range Builtin() {
		if a.ID == appID {
			return a.Kind
		}
	}
	return "generic"
}
