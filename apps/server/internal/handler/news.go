package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/neutral-news/server/internal/model"
	"github.com/neutral-news/server/internal/service"
)

type NewsHandler struct {
	news     *service.NewsService
	trending *service.TrendingService
}

func NewNewsHandler(news *service.NewsService, trending *service.TrendingService) *NewsHandler {
	return &NewsHandler{news: news, trending: trending}
}

func (h *NewsHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/latest", h.GetLatest)
	r.Get("/search", h.Search)
	r.Get("/by-keywords", h.GetByKeywords)
	r.Get("/{id}", h.GetByID)
	return r
}

func (h *NewsHandler) GetLatest(w http.ResponseWriter, r *http.Request) {
	page := parseInt(r.URL.Query().Get("page"), 1)
	limit := parseInt(r.URL.Query().Get("limit"), 10)
	category := r.URL.Query().Get("category")
	if category == "" {
		category = "all"
	}
	if limit > 50 {
		limit = 50
	}
	if limit < 1 {
		limit = 10
	}

	resp, err := h.news.GetLatestNews(page, limit, category)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *NewsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing article id")
		return
	}

	article, err := h.news.GetArticleByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]*model.Article{"article": article})
}

func (h *NewsHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		writeError(w, http.StatusBadRequest, "missing query parameter q")
		return
	}

	page := parseInt(r.URL.Query().Get("page"), 1)
	limit := parseInt(r.URL.Query().Get("limit"), 10)
	if limit > 50 {
		limit = 50
	}
	if limit < 1 {
		limit = 10
	}

	resp, err := h.news.SearchNews(q, page, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *NewsHandler) GetByKeywords(w http.ResponseWriter, r *http.Request) {
	kwParam := r.URL.Query().Get("keywords")
	if kwParam == "" {
		writeError(w, http.StatusBadRequest, "missing keywords parameter")
		return
	}

	keywords := strings.Split(kwParam, ",")
	for i := range keywords {
		keywords[i] = strings.TrimSpace(keywords[i])
	}
	var filtered []string
	for _, k := range keywords {
		if k != "" {
			filtered = append(filtered, k)
		}
	}
	if len(filtered) == 0 {
		writeError(w, http.StatusBadRequest, "no valid keywords")
		return
	}

	page := parseInt(r.URL.Query().Get("page"), 1)
	limit := parseInt(r.URL.Query().Get("limit"), 10)
	if limit > 50 {
		limit = 50
	}
	if limit < 1 {
		limit = 10
	}

	resp, err := h.news.GetNewsByKeywords(filtered, page, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *NewsHandler) GetTrending(w http.ResponseWriter, r *http.Request) {
	keywords := h.trending.GetTrending()
	writeJSON(w, http.StatusOK, map[string][]model.TrendingKeyword{"keywords": keywords})
}

func parseInt(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < 1 {
		return defaultVal
	}
	return v
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
