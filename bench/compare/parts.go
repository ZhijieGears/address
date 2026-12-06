package compare

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/address/bench/adapt/bojanz"
	"github.com/ZhijieGears/address/bench/adapt/boostport"
	"github.com/ZhijieGears/address/bench/adapt/chrismuir"
	"github.com/ZhijieGears/address/bench/adapt/cnregion"
	"github.com/ZhijieGears/address/bench/adapt/matriphe"
	"github.com/ZhijieGears/address/bench/adapt/owncontacts"
	"github.com/ZhijieGears/address/bench/adapt/owndivisions"
	"github.com/ZhijieGears/address/bench/adapt/ownparse"
	"github.com/ZhijieGears/address/bench/adapt/ownpostalformat"
	"github.com/ZhijieGears/address/bench/adapt/ownpostcodes"
	"github.com/ZhijieGears/address/bench/adapt/pupukcontacts"
	"github.com/ZhijieGears/address/bench/adapt/pupukparse"
	"github.com/ZhijieGears/address/bench/adapt/terratech"
	"github.com/ZhijieGears/address/bench/cases"
	"github.com/ZhijieGears/address/internal/casejson"
)

const Own = "自己写"

type Candidate struct {
	Name      string
	Footprint string
	Prepare   func(c map[string]any) any
	Run       func(in any) any
	Same      bool
}

func (c Candidate) Input(k map[string]any) any {
	if c.Prepare == nil {
		return k
	}
	return c.Prepare(k)
}

type Part struct {
	Name       string
	Input      []string
	Candidates []Candidate
	Check      func(got any, k map[string]any) bool
}

var Parts = []Part{
	{
		Name: "行政区划：中国", Input: []string{"value"},
		Candidates: []Candidate{
			{Name: Own, Footprint: "own-divisions-cn", Prepare: owndivisions.Prepare, Run: owndivisions.Run},
			{Name: "issue9/cnregion", Footprint: "cnregion", Prepare: cnregion.Prepare, Run: cnregion.Run, Same: true},
		},
		Check: lookupCheck,
	},
	{
		Name: "行政区划：西班牙", Input: []string{"value"},
		Candidates: []Candidate{{Name: Own, Footprint: "own-divisions-es", Prepare: owndivisions.Prepare, Run: owndivisions.Run}},
	},
	{
		Name: "邮政编码的格式", Input: []string{"value"},
		Candidates: []Candidate{
			{Name: Own, Footprint: "own-postalformat", Prepare: ownpostalformat.Prepare, Run: ownpostalformat.Run},
			{Name: "Boostport/address", Footprint: "boostport", Prepare: boostport.Prepare, Run: boostport.Run, Same: true},
			{Name: "bojanz/address", Footprint: "bojanz", Prepare: bojanz.Prepare, Run: bojanz.Run, Same: true},
			{Name: "matriphe/postcode", Footprint: "matriphe", Prepare: matriphe.Prepare, Run: matriphe.Run, Same: true},
		},
		Check: postalCheck,
	},
	{
		Name: "邮政编码查询", Input: []string{"value"},
		Candidates: []Candidate{
			{Name: Own, Footprint: "own-postcodes", Prepare: ownpostcodes.Prepare, Run: ownpostcodes.Run},
			{Name: "TerraTech/zipcodes", Footprint: "terratech", Prepare: terratech.Prepare, Run: terratech.Run, Same: true},
		},
		Check: postcodeCheck,
	},
	{
		Name: "地址解析：中国", Input: []string{"value"},
		Candidates: []Candidate{
			{Name: Own, Footprint: "own-parse-cn", Prepare: ownparse.Prepare, Run: ownparse.Run},
			{Name: "pupuk/addr", Footprint: "pupuk-addr", Prepare: pupukparse.Prepare, Run: pupukparse.Run, Same: true},
			{Name: "ChrisMuir/address-parse-china", Footprint: "chrismuir", Prepare: chrismuir.Prepare, Run: chrismuir.Run, Same: true},
		},
		Check: cnParseCheck,
	},
	{
		Name: "地址解析：西班牙", Input: []string{"value"},
		Candidates: []Candidate{{Name: Own, Footprint: "own-parse-es", Prepare: ownparse.Prepare, Run: ownparse.Run}},
	},
	{
		Name: "拆出姓名、电话、地址：中国", Input: []string{"value"},
		Candidates: []Candidate{
			{Name: Own, Footprint: "own-contacts-cn", Prepare: owncontacts.Prepare, Run: owncontacts.Run},
			{Name: "pupuk/addr", Footprint: "pupuk-addr-contacts", Prepare: pupukcontacts.Prepare, Run: pupukcontacts.Run, Same: true},
		},
		Check: contactCheck,
	},
	{
		Name: "拆出姓名、电话、地址：西班牙", Input: []string{"value"},
		Candidates: []Candidate{{Name: Own, Footprint: "own-contacts-es", Prepare: owncontacts.Prepare, Run: owncontacts.Run}},
	},
}

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}

func (p Part) OwnIndex() int {
	return slices.IndexFunc(p.Candidates, func(c Candidate) bool { return c.Name == Own })
}

func (p Part) Cases(root string) ([]map[string]any, error) {
	src, err := cases.Of(p.Name)
	if err != nil {
		return nil, err
	}
	return src.Read(p.Name, root)
}

func (p Part) BenchCandidates(cs []map[string]any) []bench.Candidate {
	out := make([]bench.Candidate, len(p.Candidates))
	for i, c := range p.Candidates {
		out[i] = bench.Candidate{Calls: make([]func(), len(cs)), Pass: make([]bool, len(cs)), Same: c.Same}
		for j, k := range cs {
			in := c.Input(k)
			out[i].Calls[j] = func() { c.Run(in) }
			out[i].Pass[j] = p.Passes(c, in, k)
		}
	}
	return out
}

func (p Part) Passes(c Candidate, in any, k map[string]any) (pass bool) {
	defer func() {
		if recover() != nil {
			pass = false
		}
	}()
	if p.Check != nil {
		return p.Check(c.Run(in), k)
	}
	want := map[string]any{}
	for f, v := range k {
		if f != "params" && f != "note" && !slices.ContainsFunc(p.Input, func(in string) bool { return strings.Split(in, ":")[0] == f }) {
			want[f] = v
		}
	}
	return casejson.Equal(c.Run(in), want)
}
