package main

import (
	"strings"

	"github.com/matriphe/postcode"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/address/bench/cases"
)

func main() {
	rules := map[string]*postcode.Postcode{}
	bench.Footprint(func() []map[string]any { return cases.MustRead("checkPostalCodes.json", "") }, func(c map[string]any) {
		cc := cases.Param(c, "country")
		p, ok := rules[cc]
		if !ok {
			var err error
			if p, err = postcode.In(cc); err != nil {
				return
			}
			rules[cc] = p
		}
		p.IsValid(strings.ToUpper(cases.Value(c)))
	})
}
