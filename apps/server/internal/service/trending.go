package service

import (
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/neutral-news/server/internal/cache"
	"github.com/neutral-news/server/internal/model"
)

const (
	trendingCacheTTL = 10 * time.Minute
	trendingTopN     = 15
	minKoRuneLen     = 2
	minEnRuneLen     = 3
)

type TrendingService struct {
	news  *NewsService
	cache *cache.Cache
}

func NewTrendingService(news *NewsService, c *cache.Cache) *TrendingService {
	return &TrendingService{news: news, cache: c}
}

func (s *TrendingService) GetTrending() []model.TrendingKeyword {
	if v, ok := s.cache.Get("trending"); ok {
		return v.([]model.TrendingKeyword)
	}

	articles := s.news.GetAllArticles()
	if len(articles) == 0 {
		_, _ = s.news.GetLatestNews(1, 50, "all")
		articles = s.news.GetAllArticles()
	}

	aliasMap := buildAliasMap(articles)

	counts := make(map[string]int)
	var mu sync.Mutex

	norm := func(w string) string {
		w = normalizeWord(w)
		if mapped, ok := aliasMap[w]; ok {
			return mapped
		}
		return w
	}

	isValid := func(w string) bool {
		if isStopWordCombined(w) {
			return false
		}
		rlen := len([]rune(w))
		if isKorean(w) {
			return rlen >= minKoRuneLen
		}
		return rlen >= minEnRuneLen
	}

	// AI-generated keywords are high quality - weight them more
	for _, a := range articles {
		for _, kw := range a.Keywords {
			k := norm(kw)
			if isValid(k) {
				mu.Lock()
				counts[k] += 3
				mu.Unlock()
			}
		}
	}

	// Title/summary word extraction as supplement (lower weight)
	for _, a := range articles {
		words := trendingExtractWords(a.Title + " " + a.Summary)
		for _, w := range words {
			k := norm(w)
			if isValid(k) {
				mu.Lock()
				counts[k]++
				mu.Unlock()
			}
		}
	}

	type kv struct {
		k string
		v int
	}
	var sorted []kv
	for k, v := range counts {
		sorted = append(sorted, kv{k, v})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].v > sorted[j].v
	})

	top := trendingTopN
	if len(sorted) < top {
		top = len(sorted)
	}
	sorted = sorted[:top]

	result := make([]model.TrendingKeyword, len(sorted))
	for i, item := range sorted {
		trend := "stable"
		if i < len(sorted)/3 {
			trend = "up"
		} else if i >= 2*len(sorted)/3 {
			trend = "down"
		}
		result[i] = model.TrendingKeyword{
			Keyword: item.k,
			Count:   item.v,
			Trend:   trend,
		}
	}

	s.cache.Set("trending", result, trendingCacheTTL)
	return result
}

// buildAliasMap creates a bidirectional mapping between keyword pairs.
// Both directions point to one canonical form so they merge in counts.
func buildAliasMap(articles []model.Article) map[string]string {
	pairs := make(map[string]string) // raw pairs: key -> value
	for _, a := range articles {
		if a.KeywordMap == nil {
			continue
		}
		for k, v := range a.KeywordMap {
			k = strings.ToLower(strings.TrimSpace(k))
			v = strings.ToLower(strings.TrimSpace(v))
			if k != "" && v != "" {
				pairs[k] = v
			}
		}
	}

	// For each pair, pick the one that already appears as a keyword.
	// Both sides map to the canonical form.
	aliases := make(map[string]string)
	for k, v := range pairs {
		// Map both forms to each other so whichever we encounter merges.
		// The canonical form is the keyword itself (k), since the AI put k in keywords[].
		aliases[v] = k
	}
	return aliases
}

func trendingExtractWords(text string) []string {
	var words []string
	var current strings.Builder
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			current.WriteRune(r)
		} else if current.Len() > 0 {
			w := normalizeWord(current.String())
			if !isStopWordCombined(w) {
				rlen := len([]rune(w))
				if (isKorean(w) && rlen >= minKoRuneLen) || (!isKorean(w) && rlen >= minEnRuneLen) {
					words = append(words, w)
				}
			}
			current.Reset()
		}
	}
	if current.Len() > 0 {
		w := normalizeWord(current.String())
		if !isStopWordCombined(w) {
			rlen := len([]rune(w))
			if (isKorean(w) && rlen >= minKoRuneLen) || (!isKorean(w) && rlen >= minEnRuneLen) {
				words = append(words, w)
			}
		}
	}
	return words
}
