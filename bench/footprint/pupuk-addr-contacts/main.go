package main

import (
	"github.com/pupuk/addr"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/address/bench/cases"
)

func main() {
	bench.Footprint(func() []map[string]any { return cases.MustRead("extractContacts.json", "CN") }, func(c map[string]any) { addr.Smart(cases.Value(c)) })
}
