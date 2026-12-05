package main

import (
	"strings"

	"github.com/bojanz/address"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/address/bench/cases"
)

func main() {
	bench.Footprint(func() []map[string]any { return cases.MustRead("checkPostalCodes.json", "") }, func(c map[string]any) {
		address.GetFormat(cases.Param(c, "country")).CheckPostalCode(strings.ToUpper(cases.Value(c)))
	})
}
