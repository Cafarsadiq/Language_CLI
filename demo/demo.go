package main

import (
	"fmt"

	lingua "github.com/Cafarsadiq/Language_CLI"
)

func main() {
	
	custom := lingua.New(
		lingua.StripHTML(),
		lingua.RemoveDiacritics(),
		lingua.NormalizeApostrophes(),
		lingua.Lowercase(),
		lingua.ContractionsEN(),
		lingua.AbbreviationsEN(),
		lingua.SymbolsEN(),
		lingua.CurrencyAndPercentEN(),
		lingua.OrdinalsEN(),
		lingua.TimeEN(),
		lingua.NumbersEN(),
		lingua.StripPunctuation('-'),
		lingua.CollapseSpaces(),
	)
	fmt.Println(custom.Normalize("e.g. cakes & teas"))

	// 2. Использование готового пресета
	en := lingua.DefaultENG()
	fmt.Println(en.Normalize("It’s 1st place & $25.50 at 15:30!"))
}
 