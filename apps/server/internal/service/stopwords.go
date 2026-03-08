package service

import "strings"

var koStopWords = map[string]bool{
	// 조사 (particles)
	"은": true, "는": true, "이": true, "가": true, "을": true, "를": true,
	"에": true, "의": true, "로": true, "으로": true, "와": true, "과": true,
	"도": true, "만": true, "까지": true, "부터": true, "보다": true,
	"에서": true, "에게": true, "한테": true, "께": true, "서": true,
	"처럼": true, "같이": true, "마저": true, "조차": true, "밖에": true,
	"라고": true, "이라고": true, "고": true, "며": true, "이며": true,

	// 의존명사·형식명사 (dependent/formal nouns)
	"것": true, "수": true, "등": true, "및": true, "때": true, "중": true,
	"뒤": true, "앞": true, "안": true, "밖": true, "후": true, "전": true,
	"간": true, "내": true, "데": true, "바": true, "줄": true, "리": true,
	"듯": true, "쪽": true, "편": true, "점": true, "번": true, "곳": true,

	// 대명사·관형사·지시어 (pronouns, determiners)
	"그": true, "저": true, "이것": true, "그것": true, "저것": true,
	"여기": true, "거기": true, "저기": true, "누구": true, "무엇": true,
	"어디": true, "언제": true, "어떻게": true, "왜": true,
	"나": true, "너": true, "우리": true, "저희": true, "자기": true,
	"이런": true, "그런": true, "저런": true, "어떤": true, "모든": true,
	"각": true, "매": true, "온": true, "첫": true,

	// 부사 (adverbs)
	"또": true, "더": true, "덜": true, "매우": true, "아주": true, "너무": true,
	"정말": true, "참": true, "꽤": true, "다": true, "잘": true, "못": true,
	"좀": true, "겨우": true, "벌써": true, "아직": true,
	"이미": true, "바로": true, "곧": true, "다시": true,

	// 접속사 (conjunctions)
	"또한": true, "그리고": true, "하지만": true, "그러나": true, "그래서": true,
	"따라서": true, "때문에": true, "그런데": true, "그래도": true, "오히려": true,
	"한편": true, "반면": true, "다만": true, "즉": true, "혹은": true,

	// 용언 어간·활용형 — 이다/하다/있다/없다/되다 계열
	"이다": true, "이고": true, "이라": true, "인": true,
	"하다": true, "한다": true, "하고": true, "하며": true, "하는": true,
	"한": true, "할": true, "함": true, "해": true, "했다": true,
	"하면": true, "해야": true, "해선": true, "해서": true, "하여": true,
	"했는데": true, "했을": true, "했던": true, "하게": true, "하도록": true,
	"있다": true, "있는": true, "있고": true, "있을": true, "있었다": true,
	"있으며": true, "있지만": true, "있어": true, "있던": true,
	"없다": true, "없는": true, "없고": true, "없을": true, "없었다": true,
	"없이": true, "없으며": true, "없어": true, "없던": true,
	"되다": true, "된다": true, "되는": true, "되고": true, "되며": true,
	"된": true, "될": true, "됐다": true, "되면": true, "되어": true, "돼": true,
	"됐는데": true, "되었다": true, "되지": true, "되도록": true,

	// 보조용언·기능동사 (auxiliary/light verbs)
	"주다": true, "오다": true, "가다": true, "나다": true,
	"두다": true, "놓다": true, "말다": true, "같다": true,
	"위한": true, "위해": true, "대한": true, "대해": true, "따른": true,
	"따라": true, "통한": true, "통해": true, "관련": true, "관한": true,
	"비롯한": true, "의한": true,

	// 관형사형 어미·연결어미 파편
	"것으로": true, "수도": true, "것이다": true, "것이": true,
	"이후": true, "이전": true, "이상": true, "이하": true,
	"다른": true, "여러": true, "일부": true, "일정": true, "지난": true,
	"올해": true, "오는": true,

	// 숫자·단위 관련
	"여": true, "개": true, "명": true, "원": true, "건": true,
	"차": true, "회": true, "일": true, "월": true, "년": true,
}

var enStopWords = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "or": true, "but": true,
	"in": true, "on": true, "at": true, "to": true, "for": true, "of": true,
	"with": true, "by": true, "from": true, "as": true, "is": true, "was": true,
	"are": true, "were": true, "be": true, "been": true, "being": true,
	"have": true, "has": true, "had": true, "do": true, "does": true, "did": true,
	"will": true, "would": true, "could": true, "should": true, "may": true,
	"might": true, "must": true, "can": true, "this": true, "that": true,
	"these": true, "those": true, "it": true, "its": true, "he": true, "she": true,
	"they": true, "we": true, "you": true, "me": true, "him": true, "her": true,
	"them": true, "us": true, "my": true, "your": true, "his": true, "our": true,
	"their": true, "what": true, "which": true, "who": true, "whom": true,
	"when": true, "where": true, "why": true, "how": true,
	"not": true, "no": true, "nor": true, "so": true, "if": true, "then": true,
	"than": true, "too": true, "very": true, "just": true, "also": true,
	"about": true, "up": true, "out": true, "into": true, "over": true,
	"after": true, "before": true, "between": true, "under": true, "again": true,
	"more": true, "most": true, "such": true, "some": true,
	"any": true, "each": true, "every": true, "all": true, "both": true,
	"other": true, "own": true, "same": true, "new": true, "said": true,
	"says": true, "according": true, "reuters": true, "neutral": true,
	"overview": true,
}

// Korean suffixes to strip for keyword normalization
var koSuffixes = []string{
	"에서는", "에서도", "으로는", "으로서", "으로도",
	"에서", "에게", "한테", "까지", "부터", "처럼", "같이",
	"으로", "이라", "에는", "에도",
	"은", "는", "이", "가", "을", "를", "에", "의", "로", "와", "과",
	"도", "만", "서", "고", "며",
}

func isStopWordCombined(w string) bool {
	if enStopWords[w] || koStopWords[w] {
		return true
	}
	return false
}

func stripKoSuffix(w string) string {
	runes := []rune(w)
	if len(runes) <= 2 {
		return w
	}
	for _, suffix := range koSuffixes {
		sr := []rune(suffix)
		if len(runes) > len(sr) && string(runes[len(runes)-len(sr):]) == suffix {
			stem := string(runes[:len(runes)-len(sr)])
			if len([]rune(stem)) >= 2 {
				return stem
			}
		}
	}
	return w
}

func isKorean(w string) bool {
	for _, r := range w {
		if r >= 0xAC00 && r <= 0xD7A3 {
			return true
		}
	}
	return false
}

func normalizeWord(w string) string {
	w = strings.ToLower(strings.TrimSpace(w))
	if isKorean(w) {
		w = stripKoSuffix(w)
	}
	return w
}
