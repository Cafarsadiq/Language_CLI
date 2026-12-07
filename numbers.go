package lingua

import (
	"regexp"
	"strconv"
	"strings"
)

const maxIntDigits = 15

var (
	ones     = [10]string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}
	teens    = [10]string{"ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
	tens     = [10]string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
	hundreds = [10]string{"", "one hundred", "two hundred", "three hundred", "four hundred", "five hundred", "six hundred", "seven hundred", "eight hundred", "nine hundred"}
	scales   = [5]string{"", "thousand", "million", "billion", "trillion"}

	numRe  = regexp.MustCompile(`\d+(?:\.\d+)?`)
	timeRe = regexp.MustCompile(`(\d{1,2}):(\d{2})`)
)

func appendTriad(dst []string, n int, hyphen bool) []string {
	if h := n / 100; h > 0 {
		dst = append(dst, hundreds[h])
	}

	r := n % 100
	if r >= 10 && r < 20 {
		return append(dst, teens[r-10])
	}
	if t := r / 10; t >= 2 {
		if o := r % 10; o > 0 {
			sep := " "
			if hyphen {
				sep = "-"
			}
			return append(dst, tens[t]+sep+ones[o])
		}
		return append(dst, tens[t])
	}
	if o := r % 10; o > 0 {
		dst = append(dst, ones[o])
	}
	return dst
}

func intToWords(n uint64, hyphen bool) string {
	if n == 0 {
		return "zero"
	}

	var groups [5]int
	for i := range groups {
		groups[i] = int(n % 1000)
		n /= 1000
	}

	var buf [15]string
	parts := buf[:0]

	for i := len(groups) - 1; i >= 0; i-- {
		if groups[i] == 0 {
			continue
		}
		parts = appendTriad(parts, groups[i], hyphen)
		if i > 0 {
			parts = append(parts, scales[i])
		}
	}
	return strings.Join(parts, " ")
}

func digitsToWords(d string) string {
	words := make([]string, len(d))
	for i := 0; i < len(d); i++ {
		words[i] = ones[d[i]-'0']
	}
	return strings.Join(words, " ")
}

func integerWords(d string) string {
	if len(d) > maxIntDigits || (len(d) > 1 && d[0] == '0') {
		return digitsToWords(d)
	}
	n, err := strconv.ParseUint(d, 10, 64)
	if err != nil {
		return digitsToWords(d)
	}
	return intToWords(n, false)
}

func NumbersEN() Step {
	return func(s string) string {
		return numRe.ReplaceAllStringFunc(s, func(m string) string {
			intPart, frac, hasFrac := strings.Cut(m, ".")
			if hasFrac {
				return " " + integerWords(intPart) + " point " + digitsToWords(frac) + " "
			}
			return " " + integerWords(intPart) + " "
		})
	}
}

func TimeEN() Step {
	return func(s string) string {
		matches := timeRe.FindAllStringSubmatchIndex(s, -1)
		if matches == nil {
			return s
		}

		var b strings.Builder
		last := 0
		for _, m := range matches {
			start, end := m[0], m[1]
			if (start > 0 && isDigit(s[start-1])) || (end < len(s) && isDigit(s[end])) {
				continue
			}

			h, errH := strconv.Atoi(s[m[2]:m[3]])
			mins, errM := strconv.Atoi(s[m[4]:m[5]])
			if errH != nil || errM != nil || h > 23 || mins > 59 {
				continue
			}

			if last == 0 {
				b.Grow(len(s) + 16)
			}

			b.WriteString(s[last:start])
			b.WriteByte(' ')
			b.WriteString(intToWords(uint64(h), false))
			switch {
			case mins == 0:
				b.WriteString(" zero zero")
			case mins < 10:
				b.WriteString(" zero ")
				b.WriteString(intToWords(uint64(mins), false))
			default:
				b.WriteByte(' ')
				b.WriteString(intToWords(uint64(mins), false))
			}
			b.WriteByte(' ')
			last = end
		}

		if last == 0 {
			return s
		}
		b.WriteString(s[last:])
		return b.String()
	}
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}
