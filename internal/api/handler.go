package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Sherlock-L/daily-writer-go/internal/store"
)

var (
	MoodChoices    = []string{"快乐", "悲伤", "愤怒", "恐惧", "厌恶", "惊讶", "平常"}
	WeatherChoices = []string{"晴天", "雨天", "多云", "雾天", "沙天", "尘天", "平常"}
	MoodDefault    = "平常"
	WeatherDefault = "平常"
)

func containsChoice(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

type Handler struct {
	Store *store.Store
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api")
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	switch {
	case path == "diaries" && r.Method == http.MethodGet:
		h.listDiaries(w, r)
	case path == "diary" && r.Method == http.MethodPost:
		h.createDiary(w, r)
	case len(parts) == 2 && parts[0] == "diary" && r.Method == http.MethodGet:
		h.getDiary(w, r, parts[1])
	case len(parts) == 2 && parts[0] == "diary" && r.Method == http.MethodPut:
		h.updateDiary(w, r, parts[1])
	case len(parts) == 2 && parts[0] == "diary" && r.Method == http.MethodDelete:
		h.deleteDiary(w, r, parts[1])
	default:
		http.NotFound(w, r)
	}
}

type envelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, body envelope) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (h *Handler) listDiaries(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(q.Get("per_page"))
	if perPage < 1 {
		perPage, _ = strconv.Atoi(q.Get("page_size"))
	}
	if perPage < 1 {
		perPage = 10
	}

	res, err := h.Store.List(r.Context(), store.ListParams{
		Page:      page,
		PerPage:   perPage,
		Search:    q.Get("search"),
		StartDate: q.Get("start_date"),
		EndDate:   q.Get("end_date"),
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, envelope{Code: 500, Message: "查询失败", Detail: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{Code: 200, Message: "查询成功", Data: res})
}

type diaryCreate struct {
	Title    string  `json:"title"`
	Content  string  `json:"content"`
	Mood     *string `json:"mood"`
	Weather  *string `json:"weather"`
	Location *string `json:"location"`
}

func (h *Handler) createDiary(w http.ResponseWriter, r *http.Request) {
	var in diaryCreate
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{Code: 400, Message: "无效请求体", Detail: err.Error()})
		return
	}
	mood := MoodDefault
	if in.Mood != nil {
		mood = *in.Mood
	}
	weather := WeatherDefault
	if in.Weather != nil {
		weather = *in.Weather
	}
	location := ""
	if in.Location != nil {
		location = *in.Location
	}
	if !containsChoice(MoodChoices, mood) {
		writeJSON(w, http.StatusBadRequest, envelope{Code: 400, Message: "无效的心情值", Detail: strings.Join(MoodChoices, ",")})
		return
	}
	if !containsChoice(WeatherChoices, weather) {
		writeJSON(w, http.StatusBadRequest, envelope{Code: 400, Message: "无效的天气值", Detail: strings.Join(WeatherChoices, ",")})
		return
	}

	d, err := h.Store.Create(r.Context(), in.Title, in.Content, mood, weather, location)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, envelope{Code: 500, Message: "保存失败", Detail: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{Code: 200, Message: "保存成功", Data: d})
}

func parseID(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

func (h *Handler) getDiary(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := parseID(idStr)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusBadRequest, envelope{Code: 400, Message: "无效的日记ID"})
		return
	}
	d, err := h.Store.GetByID(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, envelope{Code: 404, Message: "日记不存在"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, envelope{Code: 500, Message: "查询失败", Detail: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{Code: 200, Message: "查询成功", Data: d})
}

type diaryUpdate struct {
	Title    *string `json:"title"`
	Content  *string `json:"content"`
	Mood     *string `json:"mood"`
	Weather  *string `json:"weather"`
	Location *string `json:"location"`
}

func (h *Handler) updateDiary(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := parseID(idStr)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusBadRequest, envelope{Code: 400, Message: "无效的日记ID"})
		return
	}
	var in diaryUpdate
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{Code: 400, Message: "无效请求体", Detail: err.Error()})
		return
	}
	if in.Mood != nil && !containsChoice(MoodChoices, *in.Mood) {
		writeJSON(w, http.StatusBadRequest, envelope{Code: 400, Message: "无效的心情值", Detail: strings.Join(MoodChoices, ",")})
		return
	}
	if in.Weather != nil && !containsChoice(WeatherChoices, *in.Weather) {
		writeJSON(w, http.StatusBadRequest, envelope{Code: 400, Message: "无效的天气值", Detail: strings.Join(WeatherChoices, ",")})
		return
	}

	d, err := h.Store.Update(r.Context(), id, in.Title, in.Content, in.Mood, in.Weather, in.Location)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, envelope{Code: 404, Message: "日记不存在"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, envelope{Code: 500, Message: "更新失败", Detail: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{Code: 200, Message: "更新成功", Data: d})
}

func (h *Handler) deleteDiary(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := parseID(idStr)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusBadRequest, envelope{Code: 400, Message: "无效的日记ID"})
		return
	}
	err = h.Store.SoftDelete(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, envelope{Code: 404, Message: "日记不存在"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, envelope{Code: 500, Message: "删除失败", Detail: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{Code: 200, Message: "删除成功"})
}
