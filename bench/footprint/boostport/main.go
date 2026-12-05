package main

import (
	"strings"

	"github.com/Boostport/address"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/address/bench/cases"
)

func main() {
	bench.Footprint(func() []map[string]any { return cases.MustRead("checkPostalCodes.json", "") }, func(c map[string]any) {
		opts := []func(*address.Address){address.WithCountry(cases.Param(c, "country")), address.WithPostCode(strings.ToUpper(cases.Value(c)))}
		if _, area, ok := strings.Cut(cases.Param(c, "subdivision"), "-"); ok {
			opts = append(opts, address.WithAdministrativeArea(area))
		}
		_ = address.Validate(address.New(opts...))
	})
}
