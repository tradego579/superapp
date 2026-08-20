package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/lumen/superapp-zodiac-fortune/internal/model"
	"github.com/lumen/superapp-zodiac-fortune/internal/svc"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: cors(healthHandler())},
		{Method: http.MethodGet, Path: "/api/v1/meta", Handler: cors(meta(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/signs", Handler: cors(listSigns(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/signs/:id", Handler: cors(getSign(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/fortune", Handler: cors(fortune(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/zodiac/match", Handler: cors(match(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/rankings", Handler: cors(listRankings(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/tests", Handler: cors(listTests(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/tests/:id", Handler: cors(getTest(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/zodiac/tests/:id/submit", Handler: cors(submitTest(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/animals", Handler: cors(listAnimals(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/bloods", Handler: cors(listBloods(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/zodiac/combo", Handler: cors(combo(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/records", Handler: cors(listRecords(svcCtx))},
	})
}

func cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Guest-Id")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func write(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func ok(w http.ResponseWriter, data interface{}) {
	write(w, http.StatusOK, commontypes.Success(data))
}

func fail(w http.ResponseWriter, code int, msg string) {
	write(w, http.StatusOK, commontypes.Error(code, msg))
}

func guestID(r *http.Request) string {
	g := strings.TrimSpace(r.Header.Get("X-Guest-Id"))
	if g == "" {
		g = strings.TrimSpace(r.URL.Query().Get("guestId"))
	}
	if g == "" {
		return "anonymous"
	}
	if utf8.RuneCountInString(g) > 64 {
		return g[:64]
	}
	return g
}

func pathID(r *http.Request) string {
	if v := strings.TrimSpace(r.PathValue("id")); v != "" {
		return v
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	last := parts[len(parts)-1]
	if last == "submit" && len(parts) >= 2 {
		return parts[len(parts)-2]
	}
	return last
}

func decodeBody(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, v)
}

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]string{"service": "zodiac-fortune"})
	}
}

func meta(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{
			"appId":   svcCtx.Config.AppID,
			"name":    "星座运势大全",
			"tagline": "星座运势和心理测试查询",
			"ref":     "Huawei AppGallery C10400947",
		})
	}
}

func listSigns(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{"list": svcCtx.Store.ListSigns()})
	}
}

func getSign(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, okSign := svcCtx.Store.GetSign(pathID(r))
		if !okSign {
			fail(w, commontypes.CodeBadRequest, "星座不存在")
			return
		}
		ok(w, s)
	}
}

func fortune(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		signID := strings.TrimSpace(r.URL.Query().Get("signId"))
		date := strings.TrimSpace(r.URL.Query().Get("date"))
		if signID == "" {
			fail(w, commontypes.CodeBadRequest, "请选择星座")
			return
		}
		data, err := svcCtx.Store.Fortune(signID, date)
		if err != nil {
			fail(w, commontypes.CodeBadRequest, err.Error())
			return
		}
		ok(w, data)
	}
}

func match(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			SignA string `json:"signA"`
			SignB string `json:"signB"`
		}
		_ = decodeBody(r, &req)
		data, err := svcCtx.Store.Match(strings.TrimSpace(req.SignA), strings.TrimSpace(req.SignB))
		if err != nil {
			fail(w, commontypes.CodeBadRequest, err.Error())
			return
		}
		a, _ := data["signA"].(model.Sign)
		b, _ := data["signB"].(model.Sign)
		title, _ := data["title"].(string)
		body, _ := data["body"].(string)
		score, _ := data["score"].(int)
		_ = svcCtx.Store.SaveRecord(model.Record{
			GuestID: guestID(r), Kind: "match",
			Title:  a.Name + " × " + b.Name + " · " + title,
			Result: body,
			Payload: mustJSON(map[string]interface{}{"signA": req.SignA, "signB": req.SignB, "score": score}),
		})
		ok(w, data)
	}
}

func listRankings(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{"list": svcCtx.Store.ListRankings()})
	}
}

func listTests(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list := svcCtx.Store.ListQuizzes()
		out := make([]map[string]interface{}, 0, len(list))
		for _, q := range list {
			out = append(out, map[string]interface{}{
				"id": q.ID, "name": q.Name, "emoji": q.Emoji, "intro": q.Intro, "sort": q.Sort,
			})
		}
		ok(w, map[string]interface{}{"list": out})
	}
}

func getTest(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q, okQ := svcCtx.Store.GetQuiz(pathID(r))
		if !okQ || q.Status != 1 {
			fail(w, commontypes.CodeBadRequest, "测试不存在")
			return
		}
		var questions []map[string]interface{}
		_ = json.Unmarshal([]byte(q.Questions), &questions)
		for _, item := range questions {
			if opts, ok := item["options"].([]interface{}); ok {
				clean := make([]map[string]interface{}, 0, len(opts))
				for _, o := range opts {
					om, _ := o.(map[string]interface{})
					clean = append(clean, map[string]interface{}{"text": om["text"]})
				}
				item["options"] = clean
			}
		}
		ok(w, map[string]interface{}{
			"id": q.ID, "name": q.Name, "emoji": q.Emoji, "intro": q.Intro, "questions": questions,
		})
	}
}

func submitTest(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Answers []int `json:"answers"`
		}
		_ = decodeBody(r, &req)
		_, data, err := svcCtx.Store.SubmitQuiz(guestID(r), pathID(r), req.Answers)
		if err != nil {
			fail(w, commontypes.CodeBadRequest, err.Error())
			return
		}
		ok(w, data)
	}
}

func listAnimals(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{"list": svcCtx.Store.ListAnimals()})
	}
}

func listBloods(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{"list": svcCtx.Store.ListBloods()})
	}
}

func combo(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			SignID   string `json:"signId"`
			AnimalID string `json:"animalId"`
			Blood    string `json:"blood"`
		}
		_ = decodeBody(r, &req)
		data, err := svcCtx.Store.Combo(strings.TrimSpace(req.SignID), strings.TrimSpace(req.AnimalID), strings.TrimSpace(req.Blood))
		if err != nil {
			fail(w, commontypes.CodeBadRequest, err.Error())
			return
		}
		title, _ := data["title"].(string)
		summary, _ := data["summary"].(string)
		_ = svcCtx.Store.SaveRecord(model.Record{
			GuestID: guestID(r), Kind: "combo", Title: title, Result: summary,
			Payload: mustJSON(req),
		})
		ok(w, data)
	}
}

func listRecords(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{"list": svcCtx.Store.ListRecords(guestID(r), 50)})
	}
}

func mustJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}
