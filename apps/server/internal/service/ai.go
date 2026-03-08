package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode"
)

type RawArticle struct {
	Title       string
	Description string
	Content     string
	SourceName  string
	URL         string
	PublishedAt string
	Lang        string
}

type VocabItem struct {
	Word        string `json:"word"`
	Translation string `json:"translation"`
	Explanation string `json:"explanation"`
}

type SynthesisResult struct {
	Title      string            `json:"title"`
	Summary    string            `json:"summary"`
	Content    string            `json:"content"`
	Keywords   []string          `json:"keywords"`
	KeywordMap map[string]string `json:"keyword_map"`
	Vocabulary []VocabItem       `json:"vocabulary"`
}

type AIService interface {
	Synthesize(articles []RawArticle) (*SynthesisResult, error)
	SynthesizeWithLang(articles []RawArticle, lang string) (*SynthesisResult, error)
}

type OpenAIService struct {
	APIKey string
}

type AnthropicService struct {
	APIKey string
}

type FallbackAIService struct{}

var truncationRe = regexp.MustCompile(`\s*\[\+\d+ chars?\]$`)

func cleanContent(s string) string {
	return truncationRe.ReplaceAllString(s, "")
}

// --- OpenAI ---

func (s *OpenAIService) Synthesize(articles []RawArticle) (*SynthesisResult, error) {
	return s.SynthesizeWithLang(articles, "")
}

func (s *OpenAIService) SynthesizeWithLang(articles []RawArticle, lang string) (*SynthesisResult, error) {
	if s.APIKey == "" {
		return fallbackSynthesize(articles)
	}

	prompt := buildPrompt(articles)
	sysPrompt := buildSystemPrompt(lang)

	reqBody := map[string]interface{}{
		"model": "gpt-5.4",
		"messages": []map[string]string{
			{"role": "system", "content": sysPrompt},
			{"role": "user", "content": prompt},
		},
		"response_format": map[string]string{"type": "json_object"},
	}
	body, _ := json.Marshal(reqBody)

	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return fallbackSynthesize(articles)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.APIKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		return fallbackSynthesize(articles)
	}
	defer resp.Body.Close()

	var openAIResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&openAIResp); err != nil {
		return fallbackSynthesize(articles)
	}
	if len(openAIResp.Choices) == 0 || openAIResp.Choices[0].Message.Content == "" {
		return fallbackSynthesize(articles)
	}

	return parseAIResponse(strings.NewReader(openAIResp.Choices[0].Message.Content), articles)
}

// --- Anthropic ---

func (s *AnthropicService) Synthesize(articles []RawArticle) (*SynthesisResult, error) {
	return s.SynthesizeWithLang(articles, "")
}

func (s *AnthropicService) SynthesizeWithLang(articles []RawArticle, lang string) (*SynthesisResult, error) {
	if s.APIKey == "" {
		return fallbackSynthesize(articles)
	}

	prompt := buildPrompt(articles)
	sysPrompt := buildSystemPrompt(lang)

	reqBody := map[string]interface{}{
		"model":      "claude-opus-4-6",
		"max_tokens": 4096,
		"system":     sysPrompt,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}
	body, _ := json.Marshal(reqBody)

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return fallbackSynthesize(articles)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", s.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		return fallbackSynthesize(articles)
	}
	defer resp.Body.Close()

	var apiResp struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return fallbackSynthesize(articles)
	}
	if len(apiResp.Content) == 0 {
		return fallbackSynthesize(articles)
	}

	return parseAIResponse(strings.NewReader(apiResp.Content[0].Text), articles)
}

// --- Fallback ---

func (s *FallbackAIService) Synthesize(articles []RawArticle) (*SynthesisResult, error) {
	return fallbackSynthesize(articles)
}

func (s *FallbackAIService) SynthesizeWithLang(articles []RawArticle, lang string) (*SynthesisResult, error) {
	return fallbackSynthesize(articles)
}

// --- Prompts ---

const baseRules = `You are a neutral news synthesizer. Given multiple articles on the same topic from different sources, produce a single comprehensive and balanced article.

Rules:
- Present multiple perspectives without bias
- Use neutral language and avoid loaded terms
- Acknowledge differing viewpoints when they exist
- Do not favor any political or ideological stance
- The source articles may be truncated; use all available information (title, description, content) to write a thorough, complete article with multiple detailed paragraphs
- Write the full article as if you are a professional journalist, not just a summary
- The content should be at least 3-5 paragraphs of rich, informative text
- For keywords, prefer Korean terms when writing in Korean. If an English keyword has a well-known Korean equivalent, use the Korean form and include the mapping in keyword_map`

const koLangInstruction = `
IMPORTANT - Language rules:
- This article group contains Korean source articles. Write the ENTIRE output (title, summary, content) in Korean.
- If some sources are in English, translate and incorporate their information into the Korean article.
- For difficult English terms that appear in the original sources, include them in the vocabulary list with Korean translations and explanations.`

const enLangInstruction = `
IMPORTANT - Language rules:
- This article group contains ONLY English source articles with no Korean equivalent coverage. Write the ENTIRE output (title, summary, content) in English.
- Identify 5-10 difficult or domain-specific English vocabulary words that a Korean reader might not know. For each, provide Korean translation and a brief Korean explanation in the vocabulary list.
- Keywords should be in English. For each English keyword, also provide its Korean equivalent in keyword_map so trending can merge them.`

const jsonFormat = `

Respond with valid JSON only:
{
  "title": "...",
  "summary": "2-3 sentence neutral summary",
  "content": "<p>paragraph 1</p><p>paragraph 2</p>...",
  "keywords": ["keyword1", "keyword2", ...],
  "keyword_map": {"english_keyword": "한국어_키워드", ...},
  "vocabulary": [{"word": "English word", "translation": "한국어 번역", "explanation": "간단한 한국어 설명"}, ...]
}`

func buildSystemPrompt(lang string) string {
	var sb strings.Builder
	sb.WriteString(baseRules)
	if lang == "en" {
		sb.WriteString(enLangInstruction)
	} else {
		sb.WriteString(koLangInstruction)
	}
	sb.WriteString(jsonFormat)
	return sb.String()
}

func buildPrompt(articles []RawArticle) string {
	var b strings.Builder
	b.WriteString("Synthesize these articles into one comprehensive neutral article:\n\n")
	for i, a := range articles {
		langTag := ""
		if a.Lang != "" {
			langTag = " [" + strings.ToUpper(a.Lang) + "]"
		}
		b.WriteString(fmt.Sprintf("--- Article %d (%s%s) ---\n", i+1, a.SourceName, langTag))
		b.WriteString("Title: " + a.Title + "\n")
		if a.Description != "" {
			b.WriteString("Description: " + cleanContent(a.Description) + "\n")
		}
		if a.Content != "" {
			b.WriteString("Content: " + cleanContent(a.Content) + "\n")
		}
		if a.URL != "" {
			b.WriteString("Source URL: " + a.URL + "\n")
		}
		b.WriteString("\n")
	}
	return b.String()
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func parseAIResponse(r io.Reader, articles []RawArticle) (*SynthesisResult, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return fallbackSynthesize(articles)
	}

	start := bytes.Index(data, []byte("{"))
	end := bytes.LastIndex(data, []byte("}"))
	if start < 0 || end < start {
		return fallbackSynthesize(articles)
	}

	var result SynthesisResult
	if err := json.Unmarshal(data[start:end+1], &result); err != nil {
		return fallbackSynthesize(articles)
	}
	if result.Title == "" {
		result.Title = articles[0].Title
	}
	if result.Summary == "" {
		result.Summary = cleanContent(articles[0].Description)
	}
	if result.Content == "" {
		result.Content = "<p>" + escapeHTML(cleanContent(articles[0].Content)) + "</p>"
	}
	if len(result.Keywords) == 0 {
		result.Keywords = extractKeywords(articles[0].Title + " " + articles[0].Description)
	}
	if result.KeywordMap == nil {
		result.KeywordMap = make(map[string]string)
	}
	return &result, nil
}

func fallbackSynthesize(articles []RawArticle) (*SynthesisResult, error) {
	if len(articles) == 0 {
		return &SynthesisResult{Title: "No Content", Summary: "", Content: "<p></p>", Keywords: []string{}, KeywordMap: map[string]string{}}, nil
	}

	longest := articles[0]
	for _, a := range articles[1:] {
		if len(a.Content)+len(a.Description) > len(longest.Content)+len(longest.Description) {
			longest = a
		}
	}

	content := cleanContent(longest.Content)
	if content == "" {
		content = cleanContent(longest.Description)
	}
	if content == "" {
		content = longest.Title
	}

	var paragraphs []string
	for _, a := range articles {
		desc := cleanContent(a.Description)
		body := cleanContent(a.Content)
		if desc != "" {
			paragraphs = append(paragraphs, desc)
		}
		if body != "" && body != desc {
			paragraphs = append(paragraphs, body)
		}
	}

	var htmlContent strings.Builder
	for _, p := range paragraphs {
		htmlContent.WriteString("<p>" + escapeHTML(p) + "</p>")
	}
	if htmlContent.Len() == 0 {
		htmlContent.WriteString("<p>" + escapeHTML(content) + "</p>")
	}

	keywords := extractKeywords(longest.Title + " " + longest.Description + " " + content)

	return &SynthesisResult{
		Title:      longest.Title,
		Summary:    truncate(cleanContent(longest.Description), 200),
		Content:    htmlContent.String(),
		Keywords:   keywords,
		KeywordMap: make(map[string]string),
	}, nil
}

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

func extractKeywords(text string) []string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	count := make(map[string]int)
	for _, w := range words {
		w = normalizeWord(w)
		rlen := len([]rune(w))
		if isStopWordCombined(w) {
			continue
		}
		if isKorean(w) && rlen >= 2 {
			count[w]++
		} else if !isKorean(w) && rlen >= 3 {
			count[w]++
		}
	}
	var kw []string
	for w, c := range count {
		if c >= 1 {
			kw = append(kw, w)
		}
	}
	if len(kw) > 10 {
		kw = kw[:10]
	}
	return kw
}
