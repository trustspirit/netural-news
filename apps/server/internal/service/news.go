package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/neutral-news/server/internal/cache"
	"github.com/neutral-news/server/internal/model"
)

const (
	newsCacheTTL     = 30 * time.Minute
	maxRSSArticles   = 25
	maxGroupsToSynth = 10
)

// --- Unified raw article format used across all sources ---

type RawNewsArticle struct {
	Source      string
	Title       string
	Description string
	URL         string
	ImageURL    string
	PublishedAt string
	Content     string
	Lang        string // "ko" or "en"
}

// --- NewsAPI types ---

type newsAPISource struct {
	ID   interface{} `json:"id"`
	Name string      `json:"name"`
}

type newsAPIArticle struct {
	Source      newsAPISource `json:"source"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	URL         string       `json:"url"`
	URLToImage  string       `json:"urlToImage"`
	PublishedAt string       `json:"publishedAt"`
	Content     string       `json:"content"`
}

type newsAPIResponse struct {
	Status   string           `json:"status"`
	Articles []newsAPIArticle `json:"articles"`
}

// --- GNews API types ---

type gnewsArticle struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	URL         string `json:"url"`
	Image       string `json:"image"`
	PublishedAt string `json:"publishedAt"`
	Source      struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"source"`
}

type gnewsResponse struct {
	TotalArticles int            `json:"totalArticles"`
	Articles      []gnewsArticle `json:"articles"`
}

// --- Google News RSS types ---

type rssResponse struct {
	XMLName xml.Name   `xml:"rss"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Items []rssItem `xml:"item"`
}

type rssItem struct {
	Title        string            `xml:"title"`
	Link         string            `xml:"link"`
	PubDate      string            `xml:"pubDate"`
	Description  string            `xml:"description"`
	Source       rssSource         `xml:"source"`
	MediaContent []rssMediaContent `xml:"http://search.yahoo.com/mrss/ content"`
	MediaThumb   []rssMediaThumb   `xml:"http://search.yahoo.com/mrss/ thumbnail"`
	Enclosure    *rssEnclosure     `xml:"enclosure"`
}

type rssMediaContent struct {
	URL    string `xml:"url,attr"`
	Medium string `xml:"medium,attr"`
	Width  string `xml:"width,attr"`
}

type rssMediaThumb struct {
	URL    string `xml:"url,attr"`
	Width  string `xml:"width,attr"`
	Height string `xml:"height,attr"`
}

type rssEnclosure struct {
	URL  string `xml:"url,attr"`
	Type string `xml:"type,attr"`
}

type rssSource struct {
	Name string `xml:",chardata"`
	URL  string `xml:"url,attr"`
}

// --- Service ---

type NewsService struct {
	newsAPIKey  string
	gnewsAPIKey string
	ai          AIService
	cache       *cache.Cache
	articles    []model.Article
	mu          sync.RWMutex
}

func NewNewsService(newsAPIKey, gnewsAPIKey string, ai AIService, c *cache.Cache) *NewsService {
	return &NewsService{newsAPIKey: newsAPIKey, gnewsAPIKey: gnewsAPIKey, ai: ai, cache: c}
}

func (s *NewsService) GetLatestNews(page, limit int, category string) (*model.PaginatedResponse, error) {
	key := fmt.Sprintf("latest:%s:%d:%d", category, page, limit)
	if v, ok := s.cache.Get(key); ok {
		return v.(*model.PaginatedResponse), nil
	}

	articles, err := s.fetchAndSynthesize(category, "", nil)
	if err != nil {
		return nil, err
	}

	resp := paginate(articles, page, limit)
	s.cache.Set(key, resp, newsCacheTTL)
	return resp, nil
}

func (s *NewsService) GetArticleByID(id string) (*model.Article, error) {
	key := "article:" + id
	if v, ok := s.cache.Get(key); ok {
		return v.(*model.Article), nil
	}

	for _, a := range s.GetAllArticles() {
		if a.ID == id {
			s.cache.Set(key, &a, newsCacheTTL)
			return &a, nil
		}
	}

	articles, err := s.fetchAndSynthesize("all", "", nil)
	if err != nil {
		return nil, err
	}
	for _, a := range articles {
		if a.ID == id {
			s.cache.Set(key, &a, newsCacheTTL)
			return &a, nil
		}
	}
	return nil, fmt.Errorf("article not found")
}

func (s *NewsService) SearchNews(query string, page, limit int) (*model.PaginatedResponse, error) {
	key := fmt.Sprintf("search:%s:%d:%d", url.QueryEscape(query), page, limit)
	if v, ok := s.cache.Get(key); ok {
		return v.(*model.PaginatedResponse), nil
	}

	articles, err := s.fetchAndSynthesize("all", query, nil)
	if err != nil {
		return nil, err
	}

	q := strings.ToLower(query)
	var filtered []model.Article
	for _, a := range articles {
		if strings.Contains(strings.ToLower(a.Title), q) ||
			strings.Contains(strings.ToLower(a.Summary), q) ||
			strings.Contains(strings.ToLower(strings.Join(a.Keywords, " ")), q) {
			filtered = append(filtered, a)
		}
	}

	resp := paginate(filtered, page, limit)
	s.cache.Set(key, resp, newsCacheTTL)
	return resp, nil
}

func (s *NewsService) GetNewsByKeywords(keywords []string, page, limit int) (*model.PaginatedResponse, error) {
	key := fmt.Sprintf("keywords:%s:%d:%d", strings.Join(keywords, ","), page, limit)
	if v, ok := s.cache.Get(key); ok {
		return v.(*model.PaginatedResponse), nil
	}

	articles, err := s.fetchAndSynthesize("all", "", keywords)
	if err != nil {
		return nil, err
	}

	kwSet := make(map[string]bool)
	for _, k := range keywords {
		kwSet[strings.ToLower(k)] = true
	}
	var filtered []model.Article
	for _, a := range articles {
		for _, k := range a.Keywords {
			if kwSet[strings.ToLower(k)] {
				filtered = append(filtered, a)
				break
			}
		}
	}

	resp := paginate(filtered, page, limit)
	s.cache.Set(key, resp, newsCacheTTL)
	return resp, nil
}

func (s *NewsService) GetAllArticles() []model.Article {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.Article(nil), s.articles...)
}

// --- Core fetch + merge + synthesize pipeline ---

func (s *NewsService) fetchAndSynthesize(category, query string, keywords []string) ([]model.Article, error) {
	var allRaw []RawNewsArticle
	var wg sync.WaitGroup
	var mu sync.Mutex

	collect := func(fetcher func() []RawNewsArticle) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results := fetcher()
			mu.Lock()
			allRaw = append(allRaw, results...)
			mu.Unlock()
		}()
	}

	// Korean Google News RSS
	collect(func() []RawNewsArticle { return s.fetchGoogleRSS(query, keywords, "ko") })
	// International Google News RSS
	collect(func() []RawNewsArticle { return s.fetchGoogleRSS(query, keywords, "en") })

	if s.gnewsAPIKey != "" && s.gnewsAPIKey != "your_gnews_api_key" {
		collect(func() []RawNewsArticle { return s.fetchGNews(category, query, keywords) })
	}

	if s.newsAPIKey != "" && s.newsAPIKey != "your_newsapi_key" {
		// Korean news
		collect(func() []RawNewsArticle { return s.fetchNewsAPI(category, query, keywords, "ko") })
		// International English news
		collect(func() []RawNewsArticle { return s.fetchNewsAPI(category, query, keywords, "en") })
	}

	wg.Wait()

	if len(allRaw) == 0 {
		allRaw = mockArticles()
	}

	log.Printf("[news] fetched %d raw articles (ko+en) from all sources", len(allRaw))

	enrichImages(allRaw)

	groups := groupBySimilarity(allRaw)
	if len(groups) > maxGroupsToSynth {
		groups = groups[:maxGroupsToSynth]
	}
	log.Printf("[news] grouped into %d topics, synthesizing...", len(groups))

	type synthResult struct {
		idx     int
		article model.Article
	}
	results := make(chan synthResult, len(groups))
	sem := make(chan struct{}, 6)

	var synthWg sync.WaitGroup
	for idx, group := range groups {
		synthWg.Add(1)
		go func(idx int, group []RawNewsArticle) {
			defer synthWg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			lang := detectGroupLang(group)

			rawArts := make([]RawArticle, len(group))
			sources := make([]model.Source, len(group))
			var imageURL string

			for i, a := range group {
				if imageURL == "" && a.ImageURL != "" {
					imageURL = a.ImageURL
				}
				rawArts[i] = RawArticle{
					Title:       a.Title,
					Description: a.Description,
					Content:     a.Content,
					SourceName:  a.Source,
					URL:         a.URL,
					PublishedAt: a.PublishedAt,
					Lang:        a.Lang,
				}
				sources[i] = model.Source{
					Name:        a.Source,
					URL:         a.URL,
					Title:       a.Title,
					PublishedAt: a.PublishedAt,
				}
			}

			result, err := s.ai.SynthesizeWithLang(rawArts, lang)
			if err != nil {
				log.Printf("[news] synthesis failed for group %d: %v", idx, err)
				return
			}

			id := generateID(group)
			pubAt := latestDate(group)
			cat := category
			if cat == "" || cat == "all" {
				cat = "종합"
			}

			var vocab []model.VocabEntry
			for _, v := range result.Vocabulary {
				vocab = append(vocab, model.VocabEntry{
					Word:        v.Word,
					Translation: v.Translation,
					Explanation: v.Explanation,
				})
			}

			results <- synthResult{idx: idx, article: model.Article{
				ID:          id,
				Title:       result.Title,
				Summary:     result.Summary,
				Content:     result.Content,
				Sources:     sources,
				Category:    cat,
				Keywords:    result.Keywords,
				KeywordMap:  result.KeywordMap,
				Vocabulary:  vocab,
				ImageURL:    imageURL,
				PublishedAt: pubAt,
				SourceCount: len(group),
			}}
		}(idx, group)
	}

	go func() {
		synthWg.Wait()
		close(results)
	}()

	indexedArticles := make([]synthResult, 0, len(groups))
	for r := range results {
		indexedArticles = append(indexedArticles, r)
	}
	sort.Slice(indexedArticles, func(i, j int) bool {
		return indexedArticles[i].idx < indexedArticles[j].idx
	})

	articles := make([]model.Article, 0, len(indexedArticles))
	for _, r := range indexedArticles {
		articles = append(articles, r.article)
	}
	log.Printf("[news] synthesized %d articles", len(articles))

	s.mu.Lock()
	s.articles = articles
	s.mu.Unlock()

	return articles, nil
}

// detectGroupLang returns "ko" if any article in the group is Korean, "en" otherwise.
func detectGroupLang(group []RawNewsArticle) string {
	for _, a := range group {
		if a.Lang == "ko" {
			return "ko"
		}
		if hasKoreanText(a.Title) || hasKoreanText(a.Description) {
			return "ko"
		}
	}
	return "en"
}

func hasKoreanText(s string) bool {
	for _, r := range s {
		if r >= 0xAC00 && r <= 0xD7A3 {
			return true
		}
	}
	return false
}

// --- Google News RSS ---

func (s *NewsService) fetchGoogleRSS(query string, keywords []string, lang string) []RawNewsArticle {
	var rssURL string
	if lang == "ko" {
		if query != "" {
			rssURL = "https://news.google.com/rss/search?q=" + url.QueryEscape(query) + "&hl=ko&gl=KR&ceid=KR:ko"
		} else if len(keywords) > 0 {
			rssURL = "https://news.google.com/rss/search?q=" + url.QueryEscape(strings.Join(keywords, " OR ")) + "&hl=ko&gl=KR&ceid=KR:ko"
		} else {
			rssURL = "https://news.google.com/rss?hl=ko&gl=KR&ceid=KR:ko"
		}
	} else {
		if query != "" {
			rssURL = "https://news.google.com/rss/search?q=" + url.QueryEscape(query) + "&hl=en&gl=US&ceid=US:en"
		} else if len(keywords) > 0 {
			rssURL = "https://news.google.com/rss/search?q=" + url.QueryEscape(strings.Join(keywords, " OR ")) + "&hl=en&gl=US&ceid=US:en"
		} else {
			rssURL = "https://news.google.com/rss?hl=en&gl=US&ceid=US:en"
		}
	}

	resp, err := httpGet(rssURL)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	var rss rssResponse
	if err := xml.Unmarshal(body, &rss); err != nil {
		return nil
	}

	var articles []RawNewsArticle
	for _, item := range rss.Channel.Items {
		if len(articles) >= maxRSSArticles {
			break
		}

		title := item.Title
		sourceName := item.Source.Name
		if idx := strings.LastIndex(title, " - "); idx > 0 {
			title = strings.TrimSpace(title[:idx])
		}

		pubAt := parseRSSDate(item.PubDate)
		imageURL := extractRSSImage(item)
		articleURL := item.Link

		articles = append(articles, RawNewsArticle{
			Source:      sourceName,
			Title:       title,
			Description: extractDescriptionText(item.Description),
			URL:         articleURL,
			ImageURL:    imageURL,
			PublishedAt: pubAt,
			Lang:        lang,
		})

		for _, sub := range parseSubArticles(item.Description) {
			if len(articles) >= maxRSSArticles {
				break
			}
			articles = append(articles, RawNewsArticle{
				Source:      sub.source,
				Title:       sub.title,
				URL:         sub.url,
				ImageURL:    imageURL,
				PublishedAt: pubAt,
				Lang:        lang,
			})
		}
	}

	resolveGoogleLinks(articles)
	return articles
}

func resolveGoogleLinks(articles []RawNewsArticle) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, 10)

	for i := range articles {
		if !strings.Contains(articles[i].URL, "news.google.com") {
			continue
		}
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			articles[idx].URL = resolveGoogleNewsURL(articles[idx].URL)
		}(i)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(8 * time.Second):
		log.Printf("[news] google link resolution timed out")
	}
}

type subArticle struct {
	title  string
	source string
	url    string
}

var (
	liTitleRe  = regexp.MustCompile(`<a[^>]*>([^<]+)</a>`)
	liSourceRe = regexp.MustCompile(`<font[^>]*>([^<]+)</font>`)
	liHrefRe   = regexp.MustCompile(`href="([^"]+)"`)
)

func parseSubArticles(descHTML string) []subArticle {
	var subs []subArticle
	parts := strings.Split(descHTML, "<li>")
	for i, part := range parts {
		if i == 0 {
			continue
		}
		titleMatch := liTitleRe.FindStringSubmatch(part)
		sourceMatch := liSourceRe.FindStringSubmatch(part)
		hrefMatch := liHrefRe.FindStringSubmatch(part)
		if len(titleMatch) > 1 && len(sourceMatch) > 1 {
			sub := subArticle{
				title:  html.UnescapeString(titleMatch[1]),
				source: html.UnescapeString(sourceMatch[1]),
			}
			if len(hrefMatch) > 1 {
				sub.url = hrefMatch[1]
			}
			subs = append(subs, sub)
		}
	}
	return subs
}

func extractDescriptionText(descHTML string) string {
	re := regexp.MustCompile(`<[^>]+>`)
	text := re.ReplaceAllString(descHTML, " ")
	text = html.UnescapeString(text)
	text = strings.Join(strings.Fields(text), " ")
	if len(text) > 300 {
		text = text[:300]
	}
	return text
}

var imgSrcRe = regexp.MustCompile(`<img[^>]+src="([^"]+)"`)

func extractRSSImage(item rssItem) string {
	for _, mc := range item.MediaContent {
		if mc.URL != "" {
			return mc.URL
		}
	}
	for _, mt := range item.MediaThumb {
		if mt.URL != "" {
			return mt.URL
		}
	}
	if item.Enclosure != nil && strings.HasPrefix(item.Enclosure.Type, "image/") && item.Enclosure.URL != "" {
		return item.Enclosure.URL
	}
	if m := imgSrcRe.FindStringSubmatch(item.Description); len(m) > 1 {
		return m[1]
	}
	return ""
}

func parseRSSDate(s string) string {
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		"Mon, 02 Jan 2006 15:04:05 MST",
		"Mon, 02 Jan 2006 15:04:05 GMT",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format(time.RFC3339)
		}
	}
	return time.Now().Format(time.RFC3339)
}

// --- GNews API (Korean, 100 calls/day free) ---

func (s *NewsService) fetchGNews(category, query string, keywords []string) []RawNewsArticle {
	base := "https://gnews.io/api/v4/"
	var reqURL string

	if query != "" {
		reqURL = base + "search?q=" + url.QueryEscape(query) + "&lang=ko&country=kr&max=10&apikey=" + s.gnewsAPIKey
	} else if len(keywords) > 0 {
		reqURL = base + "search?q=" + url.QueryEscape(strings.Join(keywords, " OR ")) + "&lang=ko&country=kr&max=10&apikey=" + s.gnewsAPIKey
	} else {
		cat := mapCategoryGNews(category)
		reqURL = base + "top-headlines?lang=ko&country=kr&max=10&category=" + cat + "&apikey=" + s.gnewsAPIKey
	}

	resp, err := httpGet(reqURL)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var apiResp gnewsResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil
	}

	var articles []RawNewsArticle
	for _, a := range apiResp.Articles {
		articles = append(articles, RawNewsArticle{
			Source:      a.Source.Name,
			Title:       a.Title,
			Description: a.Description,
			Content:     a.Content,
			URL:         a.URL,
			ImageURL:    a.Image,
			PublishedAt: a.PublishedAt,
			Lang:        "ko",
		})
	}
	return articles
}

func mapCategoryGNews(cat string) string {
	switch cat {
	case "politics":
		return "nation"
	case "business":
		return "business"
	case "technology":
		return "technology"
	case "science":
		return "science"
	case "health":
		return "health"
	case "sports":
		return "sports"
	case "entertainment":
		return "entertainment"
	case "world":
		return "world"
	default:
		return "general"
	}
}

// --- NewsAPI.org (Korean + International) ---

func (s *NewsService) fetchNewsAPI(category, query string, keywords []string, lang string) []RawNewsArticle {
	base := "https://newsapi.org/v2/"
	var reqURL string
	pageSize := "30"

	if lang == "ko" {
		if query != "" {
			reqURL = base + "everything?q=" + url.QueryEscape(query) + "&apiKey=" + s.newsAPIKey + "&pageSize=" + pageSize + "&sortBy=publishedAt&language=ko"
		} else if len(keywords) > 0 {
			reqURL = base + "everything?q=" + url.QueryEscape(strings.Join(keywords, " OR ")) + "&apiKey=" + s.newsAPIKey + "&pageSize=" + pageSize + "&sortBy=publishedAt&language=ko"
		} else {
			cat := category
			if cat == "" || cat == "all" {
				cat = "general"
			}
			reqURL = base + "top-headlines?country=kr&category=" + url.QueryEscape(cat) + "&apiKey=" + s.newsAPIKey + "&pageSize=" + pageSize
		}
	} else {
		if query != "" {
			reqURL = base + "everything?q=" + url.QueryEscape(query) + "&apiKey=" + s.newsAPIKey + "&pageSize=" + pageSize + "&sortBy=publishedAt&language=en"
		} else if len(keywords) > 0 {
			reqURL = base + "everything?q=" + url.QueryEscape(strings.Join(keywords, " OR ")) + "&apiKey=" + s.newsAPIKey + "&pageSize=" + pageSize + "&sortBy=publishedAt&language=en"
		} else {
			cat := category
			if cat == "" || cat == "all" {
				cat = "general"
			}
			reqURL = base + "top-headlines?country=us&category=" + url.QueryEscape(cat) + "&apiKey=" + s.newsAPIKey + "&pageSize=" + pageSize
		}
	}

	resp, err := httpGet(reqURL)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var apiResp newsAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil
	}
	if apiResp.Status != "ok" {
		return nil
	}

	var articles []RawNewsArticle
	for _, a := range apiResp.Articles {
		articles = append(articles, RawNewsArticle{
			Source:      a.Source.Name,
			Title:       a.Title,
			Description: a.Description,
			Content:     a.Content,
			URL:         a.URL,
			ImageURL:    a.URLToImage,
			PublishedAt: a.PublishedAt,
			Lang:        lang,
		})
	}
	return articles
}

// --- Grouping ---

var wordRe = regexp.MustCompile(`[\p{L}\p{N}]+`)

func groupBySimilarity(articles []RawNewsArticle) [][]RawNewsArticle {
	if len(articles) == 0 {
		return nil
	}

	wordSets := make([]map[string]bool, len(articles))
	for i, a := range articles {
		words := wordRe.FindAllString(strings.ToLower(a.Title+" "+a.Description), -1)
		wordSets[i] = make(map[string]bool)
		for _, w := range words {
			if len([]rune(w)) > 1 {
				wordSets[i][w] = true
			}
		}
	}

	assigned := make([]bool, len(articles))
	var groups [][]RawNewsArticle

	for i := 0; i < len(articles); i++ {
		if assigned[i] {
			continue
		}
		group := []RawNewsArticle{articles[i]}
		assigned[i] = true
		union := make(map[string]bool)
		for w := range wordSets[i] {
			union[w] = true
		}
		for j := i + 1; j < len(articles); j++ {
			if assigned[j] {
				continue
			}
			overlap := 0
			for w := range wordSets[j] {
				if union[w] {
					overlap++
				}
			}
			total := len(wordSets[j])
			if total == 0 {
				total = 1
			}
			if float64(overlap)/float64(total) >= 0.25 {
				group = append(group, articles[j])
				assigned[j] = true
				for w := range wordSets[j] {
					union[w] = true
				}
			}
		}
		groups = append(groups, group)
	}

	sort.Slice(groups, func(i, j int) bool {
		ti := parseAnyDate(groups[i][0].PublishedAt)
		tj := parseAnyDate(groups[j][0].PublishedAt)
		return ti.After(tj)
	})

	return groups
}

// --- Helpers ---

func paginate(articles []model.Article, page, limit int) *model.PaginatedResponse {
	total := len(articles)
	start := (page - 1) * limit
	if start >= total {
		start = 0
	}
	end := start + limit
	if end > total {
		end = total
	}
	pageArticles := []model.Article{}
	if start < total {
		pageArticles = articles[start:end]
	}
	totalPages := (total + limit - 1) / limit
	if totalPages < 1 {
		totalPages = 1
	}
	return &model.PaginatedResponse{
		Articles:   pageArticles,
		Total:      total,
		Page:       page,
		TotalPages: totalPages,
	}
}

func generateID(group []RawNewsArticle) string {
	h := sha256.New()
	for _, a := range group {
		h.Write([]byte(a.URL + a.Title))
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

func latestDate(group []RawNewsArticle) string {
	best := group[0].PublishedAt
	for _, a := range group[1:] {
		if a.PublishedAt > best {
			best = a.PublishedAt
		}
	}
	if best == "" {
		best = time.Now().Format(time.RFC3339)
	}
	return best
}

func parseAnyDate(s string) time.Time {
	for _, layout := range []string{time.RFC3339, time.RFC1123Z, time.RFC1123} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func httpGet(rawURL string) (*http.Response, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", browserUA)
	return client.Do(req)
}

// resolveGoogleNewsURL follows the Google News redirect to get the actual article URL.
func resolveGoogleNewsURL(gnewsLink string) string {
	if !strings.Contains(gnewsLink, "news.google.com") {
		return gnewsLink
	}
	client := &http.Client{
		Timeout: 6 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequest("GET", gnewsLink, nil)
	if err != nil {
		return gnewsLink
	}
	req.Header.Set("User-Agent", browserUA)
	resp, err := client.Do(req)
	if err != nil {
		return gnewsLink
	}
	defer resp.Body.Close()

	if loc := resp.Header.Get("Location"); loc != "" {
		return loc
	}
	return gnewsLink
}

// enrichImages fetches og:image for articles that have no image, concurrently with a timeout.
func enrichImages(articles []RawNewsArticle) {
	var indices []int
	for i, a := range articles {
		if a.ImageURL == "" && a.URL != "" {
			indices = append(indices, i)
		}
	}
	if len(indices) == 0 {
		return
	}

	maxEnrich := 25
	if len(indices) > maxEnrich {
		indices = indices[:maxEnrich]
	}

	log.Printf("[news] enriching images for %d articles (of %d missing)", len(indices), len(indices))

	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)

	for _, idx := range indices {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if img := fetchOGImage(articles[i].URL); img != "" {
				articles[i].ImageURL = img
			}
		}(idx)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(8 * time.Second):
		log.Printf("[news] og:image enrichment timed out, continuing with partial results")
	}
}

var ogImageRe = regexp.MustCompile(`<meta[^>]+property=["']og:image["'][^>]+content=["']([^"']+)["']`)
var ogImageRe2 = regexp.MustCompile(`<meta[^>]+content=["']([^"']+)["'][^>]+property=["']og:image["']`)

const browserUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

func fetchOGImage(articleURL string) string {
	client := &http.Client{
		Timeout: 6 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			for key, vals := range via[0].Header {
				req.Header[key] = vals
			}
			return nil
		},
	}

	req, err := http.NewRequest("GET", articleURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", browserUA)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return ""
	}

	buf := make([]byte, 64*1024)
	n, _ := io.ReadAtLeast(resp.Body, buf, 1)
	if n == 0 {
		return ""
	}
	head := string(buf[:n])

	if m := ogImageRe.FindStringSubmatch(head); len(m) > 1 {
		return html.UnescapeString(m[1])
	}
	if m := ogImageRe2.FindStringSubmatch(head); len(m) > 1 {
		return html.UnescapeString(m[1])
	}
	return ""
}

func mockArticles() []RawNewsArticle {
	now := time.Now()
	return []RawNewsArticle{
		{Source: "연합뉴스", Title: "글로벌 시장 혼조세…경제 지표 엇갈려", Description: "주요 지수가 고용 지표에 따라 등락을 반복했다.", URL: "https://example.com/1", ImageURL: "https://picsum.photos/400/250?random=1", PublishedAt: now.Add(-2 * time.Hour).Format(time.RFC3339), Content: "국제 금융시장이 혼조세를 보였다.", Lang: "ko"},
		{Source: "Reuters", Title: "Global Markets Show Mixed Signals Amid Economic Data", Description: "Stock indices fluctuated as investors weighed new employment figures.", URL: "https://example.com/2", ImageURL: "https://picsum.photos/400/250?random=2", PublishedAt: now.Add(-3 * time.Hour).Format(time.RFC3339), Content: "Markets showed mixed performance today.", Lang: "en"},
		{Source: "조선일보", Title: "테크 대기업들 AI 파트너십 발표", Description: "주요 기술 기업들이 인공지능 연구 촉진을 위한 동맹을 결성했다.", URL: "https://example.com/3", ImageURL: "https://picsum.photos/400/250?random=3", PublishedAt: now.Add(-1 * time.Hour).Format(time.RFC3339), Content: "여러 선도 기술 기업이 AI 연구 자금 지원을 위한 협력을 발표했다.", Lang: "ko"},
		{Source: "CNN", Title: "Tech Giants Announce AI Partnership", Description: "Major technology companies form alliance to advance artificial intelligence.", URL: "https://example.com/4", ImageURL: "https://picsum.photos/400/250?random=4", PublishedAt: now.Add(-90 * time.Minute).Format(time.RFC3339), Content: "Several leading tech firms announced a collaborative effort.", Lang: "en"},
		{Source: "경향신문", Title: "기후 정상회의 배출 감축 합의 도출", Description: "대표단이 2030년까지 탄소 배출 감축 프레임워크에 합의했다.", URL: "https://example.com/5", ImageURL: "https://picsum.photos/400/250?random=5", PublishedAt: now.Add(-4 * time.Hour).Format(time.RFC3339), Content: "국제 기후 회담이 새로운 합의로 마무리됐다.", Lang: "ko"},
		{Source: "BBC", Title: "NASA Confirms Discovery of New Exoplanet in Habitable Zone", Description: "Astronomers have discovered a potentially habitable Earth-like planet.", URL: "https://example.com/6", ImageURL: "https://picsum.photos/400/250?random=6", PublishedAt: now.Add(-5 * time.Hour).Format(time.RFC3339), Content: "A landmark discovery was announced by NASA scientists.", Lang: "en"},
	}
}

func runeLen(s string) int {
	return len([]rune(s))
}
