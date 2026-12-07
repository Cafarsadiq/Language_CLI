package lingua

import (
	"html"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

var htmlTagRe = regexp.MustCompile(`<[^>]*>`)

func Lowercase() Step {
	return strings.ToLower
}

func YoToYe() Step {
	r := strings.NewReplacer("ё", "е", "Ё", "Е")
	return r.Replace
}

func StripHTML() Step {
	return func(s string) string {
		return html.UnescapeString(htmlTagRe.ReplaceAllString(s, " "))
	}
}

func RemoveDiacritics() Step {
	return func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.Is(unicode.Mn, r) {
				return -1
			}
			return r
		}, s)
	}
}

func StripPunctuation(keep ...rune) Step {
	keepSet := make(map[rune]bool, len(keep))
	for _, r := range keep {
		keepSet[r] = true
	}

	return func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsMark(r) {
				return -1
			}
			if keepSet[r] || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
				return r
			}
			return ' '
		}, s)
	}
}

func CollapseSpaces() Step {
	return func(s string) string {
		return strings.Join(strings.Fields(s), " ")
	}
}

func NormalizeApostrophes() Step {
	r := strings.NewReplacer(
		"’", "'",
		"‘", "'",
		"ʻ", "'",
		"ʼ", "'",
		"`", "'",
		"´", "'",
	)
	return r.Replace
}

func Replace(pairs map[string]string) Step {
	keys := make([]string, 0, len(pairs))
	for k := range pairs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}
		return keys[i] < keys[j]
	})

	return func(s string) string {
		for _, k := range keys {
			s = replaceWord(s, k, pairs[k])
		}
		return s
	}
}

func AbbreviationsEN() Step {
	return Replace(map[string]string{
		"etc.": "et cetera",
		"i.e.": "that is",
		"e.g.": "for example",
		"fig.": "figure",
	})
}

func SymbolsEN() Step {
	return Replace(map[string]string{
		"&": " and ",
	})
}

func replaceWord(s, old, repl string) string {
	if old == "" {
		return s
	}

	var b strings.Builder
	i := 0
	for {
		j := strings.Index(s[i:], old)
		if j < 0 {
			b.WriteString(s[i:])
			break
		}
		j += i
		end := j + len(old)

		if boundaryBefore(s, j) && boundaryAfter(s, end) {
			b.WriteString(s[i:j])
			b.WriteString(repl)
		} else {
			b.WriteString(s[i:end])
		}
		i = end
	}
	return b.String()
}

func boundaryBefore(s string, pos int) bool {
	if pos == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(s[:pos])
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

func boundaryAfter(s string, pos int) bool {
	if pos >= len(s) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s[pos:])
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}
