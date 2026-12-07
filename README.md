# Language_CLI

A lightweight, zero-dependency Go library for rule-based text normalization and strict alphabet validation. Built for preprocessing raw text in **Text-to-Speech (TTS)**, **Speech-to-Text (STT)**, and **NLP** pipelines.

## Why Language_CLI?

Raw text from the web or user input is full of traps for speech synthesis and NLP models: HTML tags, typographic apostrophes, numbers, currencies, time formats, contractions, and out-of-vocabulary characters.

`Language_CLI` solves this with a composable **pipeline architecture**:

- **Zero external dependencies**: built purely on the Go standard library (`unicode`, `utf8`, `strings`, `regexp`).
- **Composable steps**: chain built-in transformations or pass your own `func(string) string` functions.
- **Linguistic expansion**: converts numbers, ordinals (`1st` → `first`), currencies (`$25.50` → `twenty five dollars fifty cents`), percentages (`50%` → `fifty percent`), time (`15:30` → `fifteen thirty`), contractions (`don't` → `do not`), and abbreviations into spoken words.
- **Strict alphabet validation**: `NormalizeStrict` catches unexpected characters before they reach your downstream model.
- **Safe for concurrent use**: pipelines hold no mutable state, so a single `Normalizer` instance can be shared safely across goroutines.

---

## Installation

```bash
go get github.com/Cafarsadiq/Language_CLI
```

---

## Quick Start

### 1. Preconfigured Language Pipelines

```go
package main

import (
	"fmt"

	langcli "github.com/Cafarsadiq/Language_CLI"
)

func main() {
	// English normalization
	en := Language_CLI.DefaultENG()
	rawEN := "<p>It’s 1st place & $25.50 at 15:30 — 50% off, etc.!</p>"
	fmt.Println(en.Normalize(rawEN))
	// Output: it is first place and twenty five dollars fifty cents at fifteen thirty fifty percent off et cetera

	// Uzbek normalization
	uz := Language_CLI.DefaultUZ()
	rawUZ := "Oʻzbekiston, G‘oya!"
	fmt.Println(uz.Normalize(rawUZ))
	// Output: o'zbekiston g'oya
}
```

### 2. Strict Alphabet Validation (`NormalizeStrict`)

In TTS/STT pipelines, passing an unsupported character (such as Cyrillic inside an English dataset or an unexpanded symbol) can break tokenization. Use `NormalizeStrict` to catch it early:

```go
package main

import (
	"errors"
	"fmt"

	langcli "github.com/Cafarsadiq/Language_CLI"
)

func main() {
	en := langcli.DefaultENG()
	alphabet := langcli.NewAlphabet(langcli.CharsENG)

	samples := []string{
		"1st place, 50% off!",
		"Hello мир!",
	}

	for _, s := range samples {
		res, err := en.NormalizeStrict(s, alphabet)
		if errors.Is(err, langcli.ErrInvalidChars) {
			fmt.Printf("[REJECTED] %q -> %v\n", s, err)
			continue
		}
		fmt.Printf("[ACCEPTED] %q -> %q\n", s, res)
	}
	// Output:
	// [ACCEPTED] "1st place, 50% off!" -> "first place fifty percent off"
	// [REJECTED] "Hello мир!" -> invalid characters: "мир"
}
```

### 3. Building Custom Pipelines

Assemble a custom pipeline for any language or domain, including your own transformation steps:

```go
package main

import (
	"fmt"

	langcli "github.com/Cafarsadiq/Language_CLI"
)

func main() {
	exclaim := func(s string) string {
		return s + "!"
	}

	pipeline := langcli.New(
		langcli.StripHTML(),
		langcli.RemoveDiacritics(),
		langcli.NormalizeApostrophes(),
		langcli.Lowercase(),
		langcli.ContractionsEN(),
		langcli.AbbreviationsEN(),
		langcli.SymbolsEN(),
		langcli.CurrencyAndPercentEN(),
		langcli.OrdinalsEN(),
		langcli.TimeEN(),
		langcli.NumbersEN(),
		langcli.StripPunctuation('-'),
		langcli.CollapseSpaces(),
		exclaim,
	)

	fmt.Println(pipeline.Normalize("<p>e.g. cakes & teas.</p>"))
	// Output: for example cakes and teas!
}
```

> **Note on step order:** Place `CurrencyAndPercentEN()`, `OrdinalsEN()`, and `TimeEN()` **before** `NumbersEN()`, and all of them before `StripPunctuation()`. Otherwise, symbols like `$`, `%`, `:` and suffixes (`st`, `nd`, `rd`, `th`) get stripped—or the digits get converted in isolation—before they can be parsed properly. `NormalizeApostrophes()` and `Lowercase()` should run before dictionary matchers (`ContractionsEN()`, `AbbreviationsEN()`), and `CollapseSpaces()` should be the final cleanup step.

---

## Built-in Steps Reference

| Category | Step Function | Description | Example |
| :--- | :--- | :--- | :--- |
| **Cleanup** | `StripHTML()` | Strips HTML tags and unescapes entities | `<p>a &amp; b</p>` → `a & b` |
| | `RemoveDiacritics()` | Removes Unicode combining marks (`Mn`) | `Café` → `Cafe` |
| | `NormalizeApostrophes()` | Unifies curly/modifier apostrophes to `'` | `Oʻzbekiston` → `O'zbekiston` |
| | `StripPunctuation(keep...)` | Replaces punctuation with spaces (except `keep`) | `well-known!` → `well-known ` |
| | `CollapseSpaces()` | Trims and collapses whitespace into single spaces | `"  a   b "` → `"a b"` |
| **Case & Script** | `Lowercase()` | Converts string to lowercase | `HeLlO` → `hello` |
| | `YoToYe()` | Replaces Russian `ё`/`Ё` with `е`/`Е` | `Ёлка` → `Елка` |
| **English NLP** | `ContractionsEN()` | Expands common English contractions | `don't` → `do not` |
| | `AbbreviationsEN()` | Expands standard abbreviations | `etc.`, `e.g.` → `et cetera`, `for example` |
| | `SymbolsEN()` | Expands symbolic operators | `&` → `and` |
| | `CurrencyAndPercentEN()` | Converts USD amounts and percentages to words | `$25.50` → `twenty five dollars fifty cents` |
| | `OrdinalsEN()` | Converts ordinal numbers to words | `21st` → `twenty first` |
| | `TimeEN()` | Converts 24h/12h time to spoken words | `15:30` → `fifteen thirty` |
| | `NumbersEN()` | Converts integers and decimals to words | `2500` → `two thousand five hundred` |
| **Russian NLP** | `AbbreviationsRU()` | Expands common Russian abbreviations | `т.е.`, `и др.` → `то есть`, `и другие` |
| **Filtering** | `RemoveStopWords(words...)` | Removes specified stop words | `the cat is here` → `cat here` |
| | `Replace(pairs)` | Boundary-aware dictionary replacement | custom `map[string]string` |

---

## Current Limitations

- **Currency:** Expansion currently supports USD (`$`) only.
- **Number expansion:** Implemented for English (`NumbersEN`, `OrdinalsEN`, `TimeEN`); Uzbek and Russian pipelines currently focus on script normalization and abbreviation expansion.

---

## Project Structure

```text
Language_CLI/
├── demo/
│   └── demo.go            # Runnable usage example
├── norm.go                # Core Normalizer pipeline and Alphabet validation
├── steps.go               # Cleanup, Unicode handling, boundary-aware replacers
├── numbers.go             # Number-to-words and time expansion
├── linguistics_en.go      # Contractions, currencies, percentages, ordinals, stop words
├── normalize_test.go      # Unit tests covering pipelines, edge cases, and validation
├── go.mod
├── Makefile
├── LICENSE
└── README.md
```

## Development

```bash
make fmt        # Format code and run go vet
make test       # Run tests with race detector
make cover      # Generate HTML test coverage report
```

Without `make`:

```bash
go test -v ./...
go test -race ./...        # Note: -race requires CGO / a C compiler on Windows
```

Run the demo:

```bash
cd demo
go run .
```

## License

MIT. See the [LICENSE](LICENSE) file.
