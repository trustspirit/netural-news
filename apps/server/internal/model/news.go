package model

type Source struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Title       string `json:"title"`
	PublishedAt string `json:"publishedAt"`
}

type VocabEntry struct {
	Word        string `json:"word"`
	Translation string `json:"translation"`
	Explanation string `json:"explanation"`
}

type Article struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Summary     string            `json:"summary"`
	Content     string            `json:"content"`
	Sources     []Source          `json:"sources"`
	Category    string            `json:"category"`
	Keywords    []string          `json:"keywords"`
	KeywordMap  map[string]string `json:"keywordMap,omitempty"`
	Vocabulary  []VocabEntry      `json:"vocabulary,omitempty"`
	ImageURL    string            `json:"imageUrl"`
	PublishedAt string            `json:"publishedAt"`
	SourceCount int               `json:"sourceCount"`
}

type TrendingKeyword struct {
	Keyword string `json:"keyword"`
	Count   int    `json:"count"`
	Trend   string `json:"trend"`
}

type PaginatedResponse struct {
	Articles   []Article `json:"articles"`
	Total      int       `json:"total"`
	Page       int       `json:"page"`
	TotalPages int       `json:"totalPages"`
}
