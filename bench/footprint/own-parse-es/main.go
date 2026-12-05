package main

import (
	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/address/bench/cases"
	"github.com/ZhijieGears/address/bench/own"
)

func main() {
	bench.Footprint(func() []map[string]any { return cases.MustRead("parseAddresses.json", "ES") }, func(c map[string]any) { own.ParseAddress(c) })
}
