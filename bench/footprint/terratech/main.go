package main

import (
	"github.com/TerraTech/zipcodes/v2"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/address/bench/cases"
)

func main() {
	data := map[string]zipcodes.Zipcodes{}
	for _, cc := range []string{"CN", "ES"} {
		path, err := cases.GeonamesFile(cases.Root(), cc)
		if err != nil {
			panic(err)
		}
		if data[cc], err = zipcodes.NewByCountry(path, cc); err != nil {
			panic(err)
		}
	}
	bench.Footprint(func() []map[string]any { return cases.MustRead("lookupPostalCodes.json", "") }, func(c map[string]any) {
		_, _ = data[cases.Param(c, "country")].Lookup(cases.Value(c))
	})
}
