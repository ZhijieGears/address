package ops

import (
	"slices"
	"strings"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/address/gen"
)

// levels are the levels of each country's divisions, from the top (contract/openapi.yaml Level).
func Levels(country string) []string {
	switch country {
	case "CN":
		return []string{"province", "prefecture", "county"}
	case "ES":
		return []string{"autonomous_community", "province", "municipality"}
	}
	return nil
}

// Divisions is a country's division package with the indexes derived from it when its load unit loads: the
// divisions under each division, those of each level, and the names an address may use (Names).
type Divisions struct {
	Pack     *datapack.Pack
	country  string
	children map[string][]int32
	byLevel  map[string][]int32
	names    map[string][]int32
	maxName  int
}

// separateKey is the level whose national codes are in their own column and index (data.DivisionColumns): ES
// autonomous communities, whose codes overlap the provinces'.
func separateKey(country, level string) (index, column string) {
	if country == "ES" && level == "autonomous_community" {
		return "ccaa", "ccaa"
	}
	return "national", "code"
}

func NewDivisions(country string, p *datapack.Pack) *Divisions {
	d := &Divisions{Pack: p, country: country, children: map[string][]int32{}, byLevel: map[string][]int32{}, names: map[string][]int32{}}
	for r := range p.Rows() {
		level := p.Value(r, "level")
		key := p.Value(r, "parent_level") + " " + p.Value(r, "parent")
		d.children[key] = append(d.children[key], int32(r))
		d.byLevel[level] = append(d.byLevel[level], int32(r))
		for _, n := range nameForms(country, level, p.Value(r, "name")) {
			if !slices.Contains(d.names[n], int32(r)) {
				d.names[n] = append(d.names[n], int32(r))
			}
			d.maxName = max(d.maxName, len(n))
		}
	}
	for _, rows := range d.children {
		d.sortByCode(rows)
	}
	for _, rows := range d.byLevel {
		d.sortByCode(rows)
	}
	return d
}

func (d *Divisions) code(r int) string {
	if c := d.Pack.Value(r, "code"); c != "" {
		return c
	}
	return d.Pack.Value(r, "ccaa")
}

func (d *Divisions) sortByCode(rows []int32) {
	slices.SortStableFunc(rows, func(a, b int32) int {
		if c := strings.Compare(d.code(int(a)), d.code(int(b))); c != 0 {
			return c
		}
		fa, _ := d.Pack.Period(int(a))
		fb, _ := d.Pack.Period(int(b))
		return int(fa - fb)
	})
}

func (d *Divisions) validOn(r int, day int64) bool {
	from, to := d.Pack.Period(r)
	return from <= day && day < to
}

func (d *Divisions) Division(r int) gen.Division {
	p := d.Pack
	from, to := p.Period(r)
	out := gen.Division{Level: p.Value(r, "level"), Name: p.Value(r, "name")}
	if c := d.code(r); c != "" {
		out.Code = gen.NewOptString(c)
	}
	if iso := p.Value(r, "iso"); iso != "" {
		out.Iso = gen.NewOptString(iso)
	}
	if from != datapack.OpenFrom {
		out.ValidFrom = gen.NewOptDate(datapack.DayTime(from))
	}
	if to != datapack.OpenTo {
		out.ValidTo = gen.NewOptDate(datapack.DayTime(to))
	}
	return out
}

// at gives the row holding a national code of a level ("" for the default code space) on a day.
func (d *Divisions) at(level, code string, day int64) (int, bool) {
	index, _ := separateKey(d.country, level)
	var buf [8]int
	for _, r := range d.Pack.Find(index, code, buf[:0]) {
		if d.validOn(r, day) && (level == "" || d.Pack.Value(r, "level") == level) {
			return r, true
		}
	}
	return 0, false
}

// parentOf gives the row of the division above r on a day.
func (d *Divisions) parentOf(r int, day int64) (int, bool) {
	parent := d.Pack.Value(r, "parent")
	if parent == "" {
		return 0, false
	}
	return d.at(d.Pack.Value(r, "parent_level"), parent, day)
}

// chain gives the rows above r on a day, from the top.
func (d *Divisions) chain(r int, day int64) []int {
	var out []int
	for p, ok := d.parentOf(r, day); ok; p, ok = d.parentOf(p, day) {
		out = append(out, p)
	}
	slices.Reverse(out)
	return out
}

func (d *Divisions) divisions(rows []int) []gen.Division {
	out := make([]gen.Division, len(rows))
	for i, r := range rows {
		out[i] = d.Division(r)
	}
	return out
}

// Lookup reads one code (contract/openapi.yaml lookupDivisions). key is national or iso; level, when set, keeps
// only divisions of that level and, for a level with its own code space, looks in it.
func (d *Divisions) Lookup(key, level, value string, day int64) gen.DivisionResult {
	index := "iso"
	if key == "national" {
		index, _ = separateKey(d.country, level)
	}
	var buf [8]int
	var rows []int
	for _, r := range d.Pack.Find(index, strings.TrimSpace(value), buf[:0]) {
		if level == "" || d.Pack.Value(r, "level") == level {
			rows = append(rows, r)
		}
	}
	if len(rows) == 0 {
		return gen.DivisionResult{Status: gen.DivisionResultStatusUnknown}
	}
	before := -1
	for _, r := range rows {
		from, to := d.Pack.Period(r)
		switch {
		case from <= day && day < to:
			return d.result(gen.DivisionResultStatusValid, r, day)
		case to <= day:
			before = r
		}
	}
	if before < 0 {
		from, _ := d.Pack.Period(rows[0])
		return d.result(gen.DivisionResultStatusNotYetValid, rows[0], from)
	}
	_, to := d.Pack.Period(before)
	res := d.result(gen.DivisionResultStatusWithdrawn, before, to-1)
	for _, s := range strings.Fields(d.Pack.Value(before, "successors")) {
		if r, ok := d.at("", s, to); ok {
			res.Successors = append(res.Successors, d.Division(r))
		}
	}
	return res
}

func (d *Divisions) result(status gen.DivisionResultStatus, r int, day int64) gen.DivisionResult {
	return gen.DivisionResult{
		Status: status, Division: gen.NewOptDivision(d.Division(r)),
		Parents: d.divisions(d.chain(r, day)), Successors: []gen.Division{},
	}
}

// List answers one query of listDivisions.
func (d *Divisions) List(parent, level string, day int64) gen.DivisionListResult {
	out := gen.DivisionListResult{Status: gen.DivisionListResultStatusValid, Divisions: []gen.Division{}}
	var rows []int32
	switch {
	case parent != "":
		r, ok := -1, false
		if strings.Contains(parent, "-") {
			var buf [8]int
			for _, x := range d.Pack.Find("iso", parent, buf[:0]) {
				if d.validOn(x, day) {
					r, ok = x, true
				}
			}
		} else {
			r, ok = d.at("", parent, day)
		}
		if !ok {
			return gen.DivisionListResult{Status: gen.DivisionListResultStatusUnknown, Divisions: []gen.Division{}}
		}
		rows = d.children[d.Pack.Value(r, "level")+" "+d.code(r)]
	case level != "":
		rows = d.byLevel[level]
	default:
		rows = d.children[" "]
	}
	for _, r := range rows {
		if d.validOn(int(r), day) && (level == "" || d.Pack.Value(int(r), "level") == level) {
			out.Divisions = append(out.Divisions, d.Division(int(r)))
		}
	}
	return out
}
