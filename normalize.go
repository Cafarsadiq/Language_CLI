package lingua

import (
	"errors"
	"fmt"
)

const (
	CharsENG = " abcdefghijklmnopqrstuvwxyz"
	CharsUZ  = " abdefghijklmnopqrstuvxyz'"
)

var ErrInvalidChars = errors.New("invalid characters")

type Step func(string) string

type Normalizer struct {
	steps []Step
}

func New(steps ...Step) *Normalizer {
	clean := make([]Step, 0, len(steps))
	for _, s := range steps {
		if s != nil {
			clean = append(clean, s)
		}
	}
	return &Normalizer{steps: clean}
}

func (n *Normalizer) Normalize(s string) string {
	if n == nil {
		return s
	}
	for _, step := range n.steps {
		s = step(s)
	}
	return s
}

func (n *Normalizer) NormalizeStrict(s string, alphabet Alphabet) (string, error) {
	res := n.Normalize(s)
	if bad := alphabet.Invalid(res); len(bad) > 0 {
		return res, fmt.Errorf("%w: %q", ErrInvalidChars, string(bad))
	}
	return res, nil
}

func DefaultENG() *Normalizer {
	return New(
		StripHTML(),
		NormalizeApostrophes(),
		Lowercase(),
		AbbreviationsEN(),
		ContractionsEN(),
		CurrencyAndPercentEN(),
		OrdinalsEN(),
		TimeEN(),
		NumbersEN(),
		SymbolsEN(),
		StripPunctuation(),
		CollapseSpaces(),
	)
}

func DefaultUZ() *Normalizer {
	return New(
		StripHTML(),
		NormalizeApostrophes(),
		Lowercase(),
		StripPunctuation('\''),
		CollapseSpaces(),
	)
}

type Alphabet map[rune]struct{}

func NewAlphabet(chars string) Alphabet {
	a := make(Alphabet, len(chars))
	for _, r := range chars {
		a[r] = struct{}{}
	}
	return a
}

func (a Alphabet) Contains(r rune) bool {
	_, ok := a[r]
	return ok
}

func (a Alphabet) Invalid(s string) []rune {
	var bad []rune
	seen := make(map[rune]struct{})

	for _, r := range s {
		if a.Contains(r) {
			continue
		}
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		bad = append(bad, r)
	}
	return bad
}
