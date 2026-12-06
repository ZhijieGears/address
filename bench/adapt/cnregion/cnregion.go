package cnregion

import (
	"slices"
	"sync"
	"time"

	"github.com/issue9/cnregion/v2"
	cnregiondata "github.com/issue9/cnregion/v2/data"

	"github.com/ZhijieGears/address/bench/cases"
)

var data = sync.OnceValue(func() *cnregion.DB {
	v, err := cnregiondata.Embed("")
	if err != nil {
		panic(err)
	}
	return v
})

// noDivision are the names the National Bureau of Statistics' 统计用区划代码 (in issue9/cnregion v2.2023.1) gives
// codes that group divisions without being one (the districts of a municipality, the county-level cities under a province).
var noDivision = []string{"市辖区", "县", "省直辖县级行政区划", "自治区直辖县级行政区划"}

type input struct {
	code      string
	supported bool
	year      int
}

// Prepare takes the year of the case's date, or this year without one. issue9/cnregion v2.2023.1 has no ISO
// 3166-2 codes, so a lookup by them is unsupported.
func Prepare(c map[string]any) any {
	in := input{code: cases.Value(c), year: time.Now().Year()}
	in.supported = cases.Param(c, "key") != "iso" && len(in.code) == 6
	if t, err := time.Parse(time.DateOnly, cases.Param(c, "date")); err == nil {
		in.year = t.Year()
	}
	return in
}

// Run reads a national code from issue9/cnregion v2.2023.1 (the National Bureau of Statistics' yearly tables,
// 2009 to 2023): valid in a year a table lists the code or after the last table if that lists it, withdrawn after
// its last table, not yet valid before its first; the parents are the divisions of its first 2 and 4 digits.
func Run(a any) any {
	in, _ := a.(input)
	if !in.supported {
		return map[string]any{"status": "unsupported"}
	}
	v := data()
	r := v.Find(in.code + "000000")
	if r == nil {
		return map[string]any{"status": "unknown"}
	}
	years := r.Versions()
	status := "valid"
	switch {
	case in.year < slices.Min(years):
		status = "not_yet_valid"
	case in.year > slices.Max(years) && slices.Max(years) < slices.Max(v.Versions()):
		status = "withdrawn"
	}
	parents := []any{}
	for _, p := range []string{in.code[:2] + "0000", in.code[:4] + "00"} {
		if p == in.code {
			break
		}
		if pr := v.Find(p + "000000"); pr != nil && !slices.Contains(noDivision, pr.Name()) {
			parents = append(parents, map[string]any{"name": pr.Name()})
		}
	}
	return map[string]any{"status": status, "division": map[string]any{"code": in.code, "name": r.Name()}, "parents": parents}
}
