package address

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ZhijieGears/address/internal/casejson"
)

// readVectors reads the stored outputs of a reference into v after checking the header that names it exactly as
// candidates.yaml does, with its version and runtime (launchpad docs/platform/gears.md section 2.4).
func readVectors(t *testing.T, name string, v any, path ...string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{"tests", "sources"}, path...)...))
	var h struct {
		Reference struct {
			Name    string `json:"name"`
			Version string `json:"version"`
			Runtime string `json:"runtime"`
		} `json:"reference"`
	}
	if err == nil {
		err = casejson.Decode(b, &h)
	}
	if err == nil {
		err = casejson.Decode(b, v)
	}
	if err != nil {
		t.Fatal(err)
	}
	if r := h.Reference; r.Name != name || r.Version == "" || r.Runtime == "" {
		t.Fatalf("%v: the header names %q %q %q, not %s with its version and runtime", path, r.Name, r.Version, r.Runtime, name)
	}
}

func ask(t *testing.T, s *httptest.Server, path string, params map[string]any, value any) map[string]any {
	t.Helper()
	req := maps.Clone(params)
	req["values"] = []any{value}
	code, _, body, err := post(s.URL+path, req)
	var got struct{ Results []map[string]any }
	if err == nil && code == http.StatusOK {
		err = casejson.Decode(body, &got)
	}
	if err != nil || code != http.StatusOK || len(got.Results) != 1 {
		t.Fatalf("%s %v %v: status %d %s %v", path, params, value, code, body, err)
	}
	return got.Results[0]
}

// differences lists, per input, why the contract answers differently from a reference; a listed input must still
// differ, and every listed input must be met exactly once (launchpad docs/platform/gears.md section 2.4).
type differences map[string]string

func (d differences) check(t *testing.T, ref string, met map[string]int, key string, agree bool, detail string) {
	t.Helper()
	why, listed := d[key]
	if listed {
		met[key]++
	}
	switch {
	case listed && agree:
		t.Errorf("%s %s: listed as differing (%s) but agrees", ref, key, why)
	case !listed && !agree:
		t.Errorf("%s %s: %s", ref, key, detail)
	}
}

func (d differences) allMetOnce(t *testing.T, ref string, met map[string]int) {
	t.Helper()
	for key := range d {
		if met[key] != 1 {
			t.Errorf("%s: the difference %s is met %d times, not once", ref, key, met[key])
		}
	}
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

// jionlpDifferences: where the contract answers differently from jionlp 1.5.33, keyed by value and date.
var jionlpDifferences = differences{
	"朝阳区建国路88号 2026-12-06":                "朝阳区 is a county of both 北京市 and 长春市: the contract answers ambiguous_division, jionlp picks 朝阳区 without a province",
	"上海市浦东新区世纪大道100号 邮编200120 2026-12-06": "the contract takes the postal code out of the detail; jionlp keeps it",
	"杭州市下城区体育场路 2026-12-06":               "下城区 was abolished in 2021: on a later date the contract leaves it in the detail, jionlp replaces it by its successor 拱墅区 (change2new)",
	"杭州市下城区体育场路 2020-06-01":               "on a date before 2021 the contract reads 下城区; jionlp reads no date and answers its successor 拱墅区",
	"广东省广州市天河区体育西路１０３号 2026-12-06":        "the contract writes full-width digits as ASCII in the detail; jionlp keeps them",
	"新疆乌鲁木齐市天山区，解放北路 2026-12-06":          "the contract drops the comma that separates the detail; jionlp keeps it",
}

// TestChinaAddressesAgainstJionlp compares parseAddresses in China with jionlp 1.5.33, the reference, on every CN case
// of tests/cases/parseAddresses.json (bench/native/jionlp_vectors.py writes the vectors): the names of the province,
// the prefecture and the county and the detail, a municipality's prefecture being the province as jionlp writes it.
func TestChinaAddressesAgainstJionlp(t *testing.T) {
	var f struct {
		Vectors []struct {
			Value                          string         `json:"value"`
			Params                         map[string]any `json:"params"`
			Province, City, County, Detail *string
		} `json:"vectors"`
	}
	readVectors(t, "jionlp", &f, "jionlp", "parse-addresses.json")
	var values []string
	for _, c := range readCases(t, filepath.Join("tests", "cases", "parseAddresses.json")).Cases {
		if p, _ := c["params"].(map[string]any); p["country"] == "CN" {
			values = append(values, str(c["value"])+" "+str(p["date"]))
		}
	}
	s, path, met := installedServer(t), paths(t)["parseAddresses"], map[string]int{}
	for i, v := range f.Vectors {
		key := v.Value + " " + str(v.Params["date"])
		if i >= len(values) || values[i] != key {
			t.Fatalf("vector %d is %s, not the CN case in that place", i, key)
		}
		got := ask(t, s, path, v.Params, v.Value)
		names := map[string]string{}
		divisions, _ := got["divisions"].([]any)
		for _, d := range divisions {
			m, _ := d.(map[string]any)
			names[str(m["level"])] = str(m["name"])
		}
		city := names["prefecture"]
		if city == "" && names["county"] != "" {
			city = names["province"]
		}
		deref := func(p *string) string {
			if p == nil {
				return ""
			}
			return *p
		}
		agree := names["province"] == deref(v.Province) && city == deref(v.City) && names["county"] == deref(v.County) &&
			str(got["detail"]) == deref(v.Detail)
		jionlpDifferences.check(t, "jionlp", met, key, agree, fmt.Sprintf("own %v, jionlp %s %s %s %q", got,
			deref(v.Province), deref(v.City), deref(v.County), deref(v.Detail)))
	}
	if len(f.Vectors) != len(values) {
		t.Errorf("%d vectors for %d CN cases", len(f.Vectors), len(values))
	}
	jionlpDifferences.allMetOnce(t, "jionlp", met)
}

// pycountryLevels are the Gear's levels for pycountry 26.2.16's subdivision types.
var pycountryLevels = map[string]string{
	"Province": "province", "Municipality": "province", "Autonomous region": "province",
	"Special administrative region": "province", "Autonomous community": "autonomous_community",
	"Autonomous city in north africa": "autonomous_community",
}

// nameForms are the ways one name is written: ISO 3166-2 (pycountry) adds another language in brackets, INE joins two
// languages with a slash and puts the article after a comma (Coruña, A; Palmas, Las).
func nameForms(name string) []string {
	var out []string
	for _, n := range strings.FieldsFunc(name, func(r rune) bool { return r == '[' || r == ']' || r == '/' }) {
		n = strings.TrimSpace(n)
		out = append(out, n)
		if head, tail, ok := strings.Cut(n, ", "); ok {
			out = append(out, tail+" "+head)
		}
	}
	return out
}

// pycountryDifferences: where the contract answers differently from pycountry 26.2.16, keyed by ISO 3166-2 code.
var pycountryDifferences = differences{
	"ES-VC": "INE names the community in Valencian, Comunitat Valenciana; ISO 3166-2 in Spanish, Valenciana, Comunidad",
}

// TestDivisionsAgainstPycountry compares lookupDivisions by ISO 3166-2 code with pycountry 26.2.16, the reference, on
// every subdivision of China and Spain it lists (bench/native/pycountry_vectors.py writes the vectors): valid, at the
// level of its type, under the same parent, and for Spain by the same name in one of its forms (pycountry writes
// China's names in pinyin, the Gear in Chinese).
func TestDivisionsAgainstPycountry(t *testing.T) {
	var f struct {
		Vectors []struct {
			Value  string         `json:"value"`
			Params map[string]any `json:"params"`
			Name   string         `json:"name"`
			Type   string         `json:"type"`
			Parent *string        `json:"parent"`
		} `json:"vectors"`
	}
	readVectors(t, "pycountry", &f, "pycountry", "subdivisions.json")
	if len(f.Vectors) == 0 {
		t.Fatal("no vectors")
	}
	s, path, met, seen := installedServer(t), paths(t)["lookupDivisions"], map[string]int{}, map[string]bool{}
	for _, v := range f.Vectors {
		if seen[v.Value] {
			t.Errorf("pycountry %s: twice in the vectors", v.Value)
		}
		seen[v.Value] = true
		got := ask(t, s, path, map[string]any{"country": v.Params["country"], "date": "2026-12-06", "key": "iso"}, v.Value)
		d, _ := got["division"].(map[string]any)
		parent := ""
		if ps, _ := got["parents"].([]any); len(ps) > 0 {
			p, _ := ps[len(ps)-1].(map[string]any)
			parent = str(p["iso"])
		}
		agree := got["status"] == "valid" && str(d["level"]) == pycountryLevels[v.Type] &&
			(v.Parent == nil && parent == "" || v.Parent != nil && *v.Parent == parent)
		if v.Params["country"] == "ES" {
			agree = agree && slices.ContainsFunc(nameForms(v.Name), func(n string) bool {
				return slices.Contains(nameForms(str(d["name"])), n)
			})
		}
		pycountryDifferences.check(t, "pycountry", met, v.Value, agree, fmt.Sprintf("own %v, pycountry %+v", got, v))
	}
	pycountryDifferences.allMetOnce(t, "pycountry", met)
}

// TestSpanishPostalCodesAgainstPgeocode compares lookupPostalCodes in Spain with pgeocode 0.5.0, the reference, on the
// same GeoNames file (bench/native/pgeocode_vectors.py writes the vectors): found or not, the same places, and each
// place's community, province and INE municipality codes as pgeocode gives them for the code.
func TestSpanishPostalCodesAgainstPgeocode(t *testing.T) {
	var f struct {
		Vectors []struct {
			Value         string         `json:"value"`
			Params        map[string]any `json:"params"`
			Found         bool           `json:"found"`
			Places        []string       `json:"places"`
			StateCode     string         `json:"state_code"`
			CountyCode    string         `json:"county_code"`
			CommunityCode string         `json:"community_code"`
		} `json:"vectors"`
	}
	readVectors(t, "pgeocode", &f, "pgeocode", "postal-codes.json")
	if len(f.Vectors) == 0 {
		t.Fatal("no vectors")
	}
	s, path, seen := installedServer(t), paths(t)["lookupPostalCodes"], map[string]bool{}
	for _, v := range f.Vectors {
		if seen[v.Value] {
			t.Errorf("pgeocode %s: twice in the vectors", v.Value)
		}
		seen[v.Value] = true
		got := ask(t, s, path, v.Params, v.Value)
		var names []string
		codes := true
		places, _ := got["places"].([]any)
		for _, p := range places {
			m, _ := p.(map[string]any)
			names = append(names, str(m["name"]))
			var admin []string
			as, _ := m["admin"].([]any)
			for _, a := range as {
				am, _ := a.(map[string]any)
				admin = append(admin, str(am["code"]))
			}
			codes = codes && reflect.DeepEqual(admin, []string{v.StateCode, v.CountyCode, v.CommunityCode})
		}
		agree := (got["status"] == "found") == v.Found && (!v.Found || codes && reflect.DeepEqual(names, v.Places))
		if !agree {
			t.Errorf("pgeocode %s: own %v, pgeocode %+v", v.Value, got, v)
		}
	}
}
