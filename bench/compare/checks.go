package compare

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/ZhijieGears/address/internal/casejson"
)

func fields(got any) map[string]any {
	if m, ok := got.(map[string]any); ok {
		return m
	}
	b, err := json.Marshal(got)
	if err != nil {
		panic(err)
	}
	var m map[string]any
	if err := casejson.Decode(b, &m); err != nil {
		panic(err)
	}
	return m
}

func exact(got any, k map[string]any) bool {
	want := map[string]any{}
	for f, v := range k {
		if f != "params" && f != "note" && f != "value" {
			want[f] = v
		}
	}
	return casejson.Equal(got, want)
}

func str(m map[string]any, keys ...string) string {
	var v any = m
	for _, k := range keys {
		n, _ := v.(map[string]any)
		v = n[k]
	}
	s, _ := v.(string)
	return s
}

func names(v any) []string {
	var out []string
	l, _ := v.([]any)
	for _, d := range l {
		m, _ := d.(map[string]any)
		out = append(out, str(m, "name"))
	}
	return out
}

// lookupCheck holds the Gear's own results to the whole case, and issue9/cnregion v2.2023.1, which has no ISO
// 3166-2 codes and no dates, to the status and, for a division found, its code, its name and the names above it.
func lookupCheck(got any, k map[string]any) bool {
	if _, ok := got.(map[string]any); !ok {
		return exact(got, k)
	}
	g := fields(got)
	if str(g, "status") != str(k, "status") {
		return false
	}
	if _, ok := k["division"]; !ok {
		return true
	}
	return str(g, "division", "code") == str(k, "division", "code") && str(g, "division", "name") == str(k, "division", "name") &&
		slices.Equal(names(g["parents"]), names(k["parents"]))
}

// postalCheck holds the Gear's own results to the whole case, and Boostport/address v0.15.2 and bojanz/address
// v1.4.2, which tell no reason, to whether the code is valid.
func postalCheck(got any, k map[string]any) bool {
	if _, ok := got.(map[string]any); !ok {
		return exact(got, k)
	}
	return (str(fields(got), "status") == "valid") == (str(k, "status") == "valid")
}

// cnParseCheck holds the Gear's own results to the whole case, pupuk/addr v0.0.3 to the divisions (see
// pupukDivisions) and to the detail (it keeps the county's name at the start of the street, so it is cut), and
// ChrisMuir/address-parse-china v0.1.0, which gives no detail, to the divisions only.
func cnParseCheck(got any, k map[string]any) bool {
	if _, ok := got.(map[string]any); !ok {
		return exact(got, k)
	}
	g := fields(got)
	if _, ok := g["street"]; !ok {
		return pupukDivisions(g, k["divisions"])
	}
	return pupukDivisions(g, k["divisions"]) && strings.TrimPrefix(str(g, "street"), str(g, "county")) == str(k, "detail")
}

// pupukDivisions compares the province, city and county pupuk/addr v0.0.3 or ChrisMuir/address-parse-china v0.1.0
// gives with the expected divisions. They name divisions by short names (北京, 深圳, 南山) and a municipality's city
// by its full name or as 辖区 (from 市辖区 of the National Bureau of Statistics' tables), so a name counts if it starts
// the expected one, and a municipality's city is the province or 辖区.
func pupukDivisions(g map[string]any, divisions any) bool {
	want := map[string]string{}
	l, _ := divisions.([]any)
	for _, d := range l {
		m, _ := d.(map[string]any)
		want[str(m, "level")] = str(m, "name")
	}
	city := want["prefecture"]
	if city == "" && want["county"] != "" {
		city = want["province"]
	}
	same := func(got, want string) bool { return got == want || got != "" && strings.HasPrefix(want, got) }
	municipality := want["prefecture"] == "" && want["county"] != "" && (str(g, "city") == "辖区" || str(g, "city") == "市辖区")
	return same(str(g, "province"), want["province"]) && (municipality || same(str(g, "city"), city)) && same(str(g, "county"), want["county"])
}

// contactCheck holds the Gear's own results to the whole case, and pupuk/addr v0.0.3 to the name, the first
// telephone number (its digits, the national number with or without the trunk prefix 0) and the divisions; its street keeps parts of the name and labels, so the
// detail is not compared.
func contactCheck(got any, k map[string]any) bool {
	if _, ok := got.(map[string]any); !ok {
		return exact(got, k)
	}
	g := fields(got)
	phone := ""
	if l, _ := k["phones"].([]any); len(l) > 0 {
		m, _ := l[0].(map[string]any)
		phone = strings.TrimPrefix(str(m, "normalized"), "+86")
	}
	parsed, _ := k["parsed"].(map[string]any)
	mobile := strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, str(g, "mobile"))
	return str(g, "name") == str(k, "name") && (mobile == phone || mobile == "0"+phone) && pupukDivisions(g, parsed["divisions"])
}

// postcodeCheck holds the Gear's own results to the whole case, and TerraTech/zipcodes v2.1.0, which keeps
// GeoNames' place name, first admin name and coordinates, to the status and the names of the places in order.
func postcodeCheck(got any, k map[string]any) bool {
	if _, ok := got.(map[string]any); !ok {
		return exact(got, k)
	}
	g := fields(got)
	var want []string
	l, _ := k["places"].([]any)
	for _, p := range l {
		m, _ := p.(map[string]any)
		want = append(want, str(m, "name"))
	}
	var gotNames []string
	n, _ := g["names"].([]string)
	gotNames = append(gotNames, n...)
	return str(g, "status") == str(k, "status") && slices.Equal(gotNames, want)
}
