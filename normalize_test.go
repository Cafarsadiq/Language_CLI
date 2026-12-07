package lingua

import (
	"errors"
	"testing"
)

func TestIntToWords(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   uint64
		want string
	}{
		{0, "zero"},
		{1, "one"},
		{11, "eleven"},
		{21, "twenty one"},
		{101, "one hundred one"},
		{1000, "one thousand"},
		{2001, "two thousand one"},
		{11000, "eleven thousand"},
		{21000, "twenty one thousand"},
		{2500, "two thousand five hundred"},
		{1000000, "one million"},
		{1234567, "one million two hundred thirty four thousand five hundred sixty seven"},
	}

	for _, tt := range tests {
		if got := intToWords(tt.in, false); got != tt.want {
			t.Errorf("intToWords(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNumbersEN(t *testing.T) {
	t.Parallel()

	n := New(NumbersEN(), CollapseSpaces())
	tests := []struct {
		in, want string
	}{
		{"2500", "two thousand five hundred"},
		{"3.5", "three point five"},
		{"1.1", "one point one"},
		{"0.25", "zero point two five"},
		{"2.02", "two point zero two"},
		{"007", "zero zero seven"},
		{"bought 3 apples", "bought three apples"},
		{"10, 20", "ten , twenty"},
	}

	for _, tt := range tests {
		if got := n.Normalize(tt.in); got != tt.want {
			t.Errorf("Normalize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestLinguisticsEN(t *testing.T) {
	t.Parallel()

	n := DefaultENG()
	tests := []struct {
		in, want string
	}{
		{"I'm sure it's $25.50", "i am sure it is twenty five dollars fifty cents"},
		{"Only $1 left, 50% off!", "only one dollar left fifty percent off"},
		{"1st place and 21st century", "first place and twenty first century"},
		{"2nd, 3rd, 12th, 20th", "second third twelfth twentieth"},
	}

	for _, tt := range tests {
		if got := n.Normalize(tt.in); got != tt.want {
			t.Errorf("Normalize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestRemoveStopWords(t *testing.T) {
	t.Parallel()

	step := RemoveStopWords("the", "is", "at", "on")
	got := step("the cat is on the mat")
	if got != "cat mat" {
		t.Errorf("got %q, want \"cat mat\"", got)
	}
}

func TestTimeEN(t *testing.T) {
	t.Parallel()

	n := New(TimeEN(), CollapseSpaces())
	tests := []struct {
		in, want string
	}{
		{"15:30", "fifteen thirty"},
		{"09:05", "nine zero five"},
		{"00:00", "zero zero zero"},
		{"at 8:15 in the morning", "at eight fifteen in the morning"},
		{"25:99", "25:99"},
		{"2024:12", "2024:12"},
	}

	for _, tt := range tests {
		if got := n.Normalize(tt.in); got != tt.want {
			t.Errorf("Normalize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSimpleSteps(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		step Step
		in   string
		want string
	}{
		{"lowercase", Lowercase(), "HeLlO", "hello"},
		{"diacritics", RemoveDiacritics(), "Cafe\u0301 & nai\u0308ve", "Cafe & naive"},
		{"symbols en", SymbolsEN(), "Cafe & naive", "Cafe  and  naive"},
		{"collapse", CollapseSpaces(), "  a   b\t\nc ", "a b c"},
		{"punct", StripPunctuation(), "Hello, world! :)", "Hello  world    "},
		{"punct keep", StripPunctuation('-'), "well-known, fact", "well-known  fact"},
		{"html", StripHTML(), "<p>a &amp; b</p>", " a & b "},
		{"apostrophes", NormalizeApostrophes(), "it’s don‘t", "it's don't"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.step(tt.in); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAbbreviationsEN(t *testing.T) {
	t.Parallel()

	step := AbbreviationsEN()
	tests := []struct {
		in, want string
	}{
		{"apples, pears, etc.", "apples, pears, et cetera"},
		{"i.e. yes", "that is yes"},
		{"e.g. dogs and cats", "for example dogs and cats"},
		{"see fig. 5", "see figure 5"},
		{"abfig.", "abfig."},
	}

	for _, tt := range tests {
		if got := step(tt.in); got != tt.want {
			t.Errorf("AbbreviationsEN(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestDefaultENG(t *testing.T) {
	t.Parallel()

	n := DefaultENG()
	tests := []struct {
		in, want string
	}{
		{
			"Meeting at 15:30, price 2500 usd.",
			"meeting at fifteen thirty price two thousand five hundred usd",
		},
		{"<b>Tree</b>, etc.!", "tree et cetera"},
		{"Hello, world", "hello world"},
		{"Cafe & naive", "cafe and naive"},
	}

	for _, tt := range tests {
		if got := n.Normalize(tt.in); got != tt.want {
			t.Errorf("Normalize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestDefaultUZ(t *testing.T) {
	t.Parallel()

	n := DefaultUZ()
	got := n.Normalize("Oʻzbekiston, G‘oya!")
	want := "o'zbekiston g'oya"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNormalizeStrict(t *testing.T) {
	t.Parallel()

	n := DefaultENG()
	alphabet := NewAlphabet(CharsENG)

	t.Run("valid", func(t *testing.T) {
		got, err := n.NormalizeStrict("Hello, world!", alphabet)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "hello world" {
			t.Errorf("got %q, want \"hello world\"", got)
		}
	})

	t.Run("invalid chars", func(t *testing.T) {
		_, err := n.NormalizeStrict("hello мир", alphabet)
		if !errors.Is(err, ErrInvalidChars) {
			t.Fatalf("err = %v, want ErrInvalidChars", err)
		}
	})
}

func TestNormalizerEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("custom step", func(t *testing.T) {
		exclaim := func(s string) string { return s + "!" }
		n := New(Lowercase(), exclaim)

		if got := n.Normalize("HELLO"); got != "hello!" {
			t.Errorf("got %q, want \"hello!\"", got)
		}
	})

	t.Run("nil steps ignored", func(t *testing.T) {
		n := New(nil, Lowercase(), nil)
		if got := n.Normalize("ABC"); got != "abc" {
			t.Errorf("got %q, want \"abc\"", got)
		}
	})

	t.Run("nil receiver", func(t *testing.T) {
		var n *Normalizer
		if got := n.Normalize("ABC"); got != "ABC" {
			t.Errorf("got %q, want \"ABC\"", got)
		}
	})
}
