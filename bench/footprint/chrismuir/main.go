package main

import (
	apc "github.com/ChrisMuir/address-parse-china"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/address/bench/cases"
)

func main() {
	bench.Footprint(func() []map[string]any { return cases.MustRead("parseAddresses.json", "CN") }, func(c map[string]any) {
		apc.GeoLocate([]string{cases.Value(c)})
	})
}
