package main

import (
	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/address/bench/cases"
	"github.com/ZhijieGears/address/bench/own"
)

func main() {
	bench.Footprint(func() []map[string]any { return cases.MustRead("lookupPostalCodes.json", "") }, func(c map[string]any) { own.LookupPostalCode(c) })
}
