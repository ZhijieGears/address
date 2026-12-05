package main

import (
	cnregiondata "github.com/issue9/cnregion/v2/data"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/address/bench/cases"
)

func main() {
	v, err := cnregiondata.Embed("")
	if err != nil {
		panic(err)
	}
	bench.Footprint(func() []map[string]any { return cases.MustRead("lookupDivisions.json", "CN") }, func(c map[string]any) {
		if code := cases.Value(c); len(code) == 6 {
			if r := v.Find(code + "000000"); r != nil {
				r.Versions()
				v.Find(code[:2] + "0000000000")
				v.Find(code[:4] + "00000000")
			}
		}
	})
}
