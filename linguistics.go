package lingua

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	currencyRe = regexp.MustCompile(`\$[0-9]+(\.[0-9]{1,2})?\b`)
	percentRe  = regexp.MustCompile(`\b[0-9]+(\.[0-9]+)?%`)
	ordinalRe  = regexp.MustCompile(`\b[0-9]+(st|nd|rd|th)\b`)

	irregularOrdinals = map[string]string{
		"one":    "first",
		"two":    "second",
		"three":  "third",
		"five":   "fifth",
		"eight":  "eighth",
		"nine":   "ninth",
		"twelve": "twelfth",
	}
)

func ContractionsEN() Step {
	return Replace(map[string]string{
		"i'm":       "i am",
		"you're":    "you are",
		"he's":      "he is",
		"she's":     "she is",
		"it's":      "it is",
		"we're":     "we are",
		"they're":   "they are",
		"i've":      "i have",
		"you've":    "you have",
		"we've":     "we have",
		"they've":   "they have",
		"i'll":      "i will",
		"you'll":    "you will",
		"he'll":     "he will",
		"she'll":    "she will",
		"we'll":     "we will",
		"they'll":   "they will",
		"isn't":     "is not",
		"aren't":    "are not",
		"wasn't":    "was not",
		"weren't":   "were not",
		"don't":     "do not",
		"doesn't":   "does not",
		"didn't":    "did not",
		"can't":     "cannot",
		"couldn't":  "could not",
		"won't":     "will not",
		"wouldn't":  "would not",
		"shouldn't": "should not",
	})
}

func CurrencyAndPercentEN() Step {
	return func(s string) string {
		s = currencyRe.ReplaceAllStringFunc(s, func(match string) string {
			clean := strings.TrimPrefix(match, "$")
			dollarStr, centStr, hasCents := strings.Cut(clean, ".")

			dollars, err := strconv.ParseUint(dollarStr, 10, 64)
			if err != nil {
				return match
			}

			var b strings.Builder
			b.WriteString(intToWords(dollars, false))
			if dollars == 1 {
				b.WriteString(" dollar")
			} else {
				b.WriteString(" dollars")
			}

			if hasCents && centStr != "" {
				if len(centStr) == 1 {
					centStr += "0"
				}
				cents, err := strconv.ParseUint(centStr, 10, 64)
				if err == nil && cents > 0 {
					b.WriteByte(' ')
					b.WriteString(intToWords(cents, false))
					if cents == 1 {
						b.WriteString(" cent")
					} else {
						b.WriteString(" cents")
					}
				}
			}

			return b.String()
		})

		s = percentRe.ReplaceAllStringFunc(s, func(match string) string {
			num := strings.TrimSuffix(match, "%")
			return num + " percent"
		})

		return s
	}
}

func OrdinalsEN() Step {
	return func(s string) string {
		return ordinalRe.ReplaceAllStringFunc(s, func(match string) string {
			numStr := match[:len(match)-2]
			n, err := strconv.ParseUint(numStr, 10, 64)
			if err != nil {
				return match
			}
			return toOrdinalWord(intToWords(n, false))
		})
	}
}

func toOrdinalWord(words string) string {
	idx := strings.LastIndexByte(words, ' ')
	prefix, last := "", words
	if idx >= 0 {
		prefix = words[:idx+1]
		last = words[idx+1:]
	}

	if irr, ok := irregularOrdinals[last]; ok {
		return prefix + irr
	}
	if strings.HasSuffix(last, "y") {
		return prefix + strings.TrimSuffix(last, "y") + "ieth"
	}
	return prefix + last + "th"
}

func RemoveStopWords(words ...string) Step {
	stop := make(map[string]struct{}, len(words))
	for _, w := range words {
		stop[strings.ToLower(w)] = struct{}{}
	}

	return func(s string) string {
		fields := strings.Fields(s)
		out := make([]string, 0, len(fields))
		for _, f := range fields {
			if _, ok := stop[f]; !ok {
				out = append(out, f)
			}
		}
		return strings.Join(out, " ")
	}
}
