package compare

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	boostport "github.com/Boostport/address"
	bojanz "github.com/bojanz/address"
	"github.com/issue9/cnregion/v2"
	cnregiondata "github.com/issue9/cnregion/v2/data"
	"github.com/pupuk/addr"

	"github.com/ZhijieGears/address/bench/cases"
	"github.com/ZhijieGears/address/bench/own"
)

func country(code string) func(c map[string]any) bool {
	return func(c map[string]any) bool { return cases.Param(c, "country") == code }
}

func parts() []Part {
	lookup := func(c map[string]any) any { return own.LookupDivision(c) }
	parse := func(c map[string]any) any { return own.ParseAddress(c) }
	return []Part{
		{
			Name: "行政区划：中国", File: "lookupDivisions.json", Select: country("CN"), Input: []string{"value"},
			Candidates: []Candidate{
				{Name: Own, Footprint: "own-divisions-cn", Run: lookup},
				{Name: "issue9/cnregion", Footprint: "cnregion", Run: cnregionLookup, Same: true},
			},
			Check: lookupCheck,
		},
		{
			Name: "行政区划：西班牙", File: "lookupDivisions.json", Select: country("ES"), Input: []string{"value"},
			Candidates: []Candidate{{Name: Own, Footprint: "own-divisions-es", Run: lookup}},
		},
		{
			Name: "邮政编码的格式", File: "checkPostalCodes.json", Input: []string{"value"},
			Candidates: []Candidate{
				{Name: Own, Footprint: "own-postalformat", Run: func(c map[string]any) any { return own.CheckPostalCode(c) }},
				{Name: "Boostport/address", Footprint: "boostport", Run: boostportCheck, Same: true},
				{Name: "bojanz/address", Footprint: "bojanz", Run: bojanzCheck, Same: true},
			},
			Check: postalCheck,
		},
		{
			Name: "邮政编码查询", File: "lookupPostalCodes.json", Input: []string{"value"},
			Candidates: []Candidate{{Name: Own, Footprint: "own-postcodes", Run: func(c map[string]any) any { return own.LookupPostalCode(c) }}},
		},
		{
			Name: "地址解析：中国", File: "parseAddresses.json", Select: country("CN"), Input: []string{"value"},
			Candidates: []Candidate{
				{Name: Own, Footprint: "own-parse-cn", Run: parse},
				{Name: "pupuk/addr", Footprint: "pupuk-addr", Run: pupukParse, Same: true},
			},
			Check: cnParseCheck,
		},
		{
			Name: "拆出姓名、电话、地址：中国", File: "extractContacts.json", Select: country("CN"), Input: []string{"value"},
			Candidates: []Candidate{
				{Name: Own, Footprint: "own-contacts-cn", Run: func(c map[string]any) any { return own.ExtractContact(c) }},
				{Name: "pupuk/addr", Footprint: "pupuk-addr-contacts", Run: pupukContacts, Same: true},
			},
			Check: contactCheck,
		},
		{
			Name: "拆出姓名、电话、地址：西班牙", File: "extractContacts.json", Select: country("ES"), Input: []string{"value"},
			Candidates: []Candidate{{Name: Own, Footprint: "own-contacts-es", Run: func(c map[string]any) any { return own.ExtractContact(c) }}},
		},
		{
			Name: "地址解析：西班牙", File: "parseAddresses.json", Select: country("ES"), Input: []string{"value"},
			Candidates: []Candidate{{Name: Own, Footprint: "own-parse-es", Run: parse}},
		},
	}
}

func fields(got any) map[string]any {
	if m, ok := got.(map[string]any); ok {
		return m
	}
	b, err := json.Marshal(got)
	if err != nil {
		panic(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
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
	return reflect.DeepEqual(fields(got), want)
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

var cnregionData = sync.OnceValue(func() *cnregion.DB {
	v, err := cnregiondata.Embed("")
	if err != nil {
		panic(err)
	}
	return v
})

// cnregionNoDivision are the names the National Bureau of Statistics' 统计用区划代码 (in issue9/cnregion v2.2023.1)
// gives codes that group divisions without being one (the districts of a municipality, the county-level cities under a province).
var cnregionNoDivision = []string{"市辖区", "县", "省直辖县级行政区划", "自治区直辖县级行政区划"}

// cnregionLookup reads a national code from issue9/cnregion v2.2023.1 (the National Bureau of Statistics' yearly tables,
// 2009 to 2023): valid in a year a table lists the code or after the last table if that lists it, withdrawn after
// its last table, not yet valid before its first; the parents are the divisions of its first 2 and 4 digits. It has
// no ISO 3166-2 codes, so a lookup by them fails.
func cnregionLookup(c map[string]any) any {
	code := cases.Value(c)
	if cases.Param(c, "key") == "iso" || len(code) != 6 {
		return map[string]any{"status": "unsupported"}
	}
	v := cnregionData()
	r := v.Find(code + "000000")
	if r == nil {
		return map[string]any{"status": "unknown"}
	}
	year := time.Now().Year()
	if t, err := time.Parse(time.DateOnly, cases.Param(c, "date")); err == nil {
		year = t.Year()
	}
	years := r.Versions()
	status := "valid"
	switch {
	case year < slices.Min(years):
		status = "not_yet_valid"
	case year > slices.Max(years) && slices.Max(years) < slices.Max(v.Versions()):
		status = "withdrawn"
	}
	parents := []any{}
	for _, p := range []string{code[:2] + "0000", code[:4] + "00"} {
		if p == code {
			break
		}
		if pr := v.Find(p + "000000"); pr != nil && !slices.Contains(cnregionNoDivision, pr.Name()) {
			parents = append(parents, map[string]any{"name": pr.Name()})
		}
	}
	return map[string]any{"status": status, "division": map[string]any{"code": code, "name": r.Name()}, "parents": parents}
}

// postalCheck holds the Gear's own results to the whole case, and Boostport/address v0.15.2 and bojanz/address
// v1.4.2, which tell no reason, to whether the code is valid.
func postalCheck(got any, k map[string]any) bool {
	if _, ok := got.(map[string]any); !ok {
		return exact(got, k)
	}
	return (str(fields(got), "status") == "valid") == (str(k, "status") == "valid")
}

func normalized(c map[string]any) string {
	return strings.ToUpper(strings.Join(strings.Fields(cases.Value(c)), " "))
}

// boostportCheck validates an address holding only the country, the postal code and the subdivision's code: of
// the errors Boostport/address v0.15.2 may give, only ErrInvalidPostCode concerns the check.
func boostportCheck(c map[string]any) any {
	opts := []func(*boostport.Address){boostport.WithCountry(cases.Param(c, "country")), boostport.WithPostCode(normalized(c))}
	if _, area, ok := strings.Cut(cases.Param(c, "subdivision"), "-"); ok {
		opts = append(opts, boostport.WithAdministrativeArea(area))
	}
	if errors.Is(boostport.Validate(boostport.New(opts...)), boostport.ErrInvalidPostCode) {
		return map[string]any{"status": "invalid"}
	}
	return map[string]any{"status": "valid"}
}

// bojanzCheck checks the code against the country's pattern; bojanz/address v1.4.2 has no pattern per subdivision.
func bojanzCheck(c map[string]any) any {
	f := bojanz.GetFormat(cases.Param(c, "country"))
	if f.PostalCodePattern == "" {
		return map[string]any{"status": "no_postal_codes"}
	}
	if f.CheckPostalCode(normalized(c)) {
		return map[string]any{"status": "valid"}
	}
	return map[string]any{"status": "invalid"}
}

func pupukParse(c map[string]any) any {
	a := addr.Smart(cases.Value(c))
	return map[string]any{"province": a.Province, "city": a.City, "county": a.Region, "street": a.Street}
}

// cnParseCheck holds the Gear's own results to the whole case, and pupuk/addr v0.0.3 to the divisions (see
// pupukDivisions) and to the detail; pupuk/addr keeps the county's name at the start of the street, so it is cut.
func cnParseCheck(got any, k map[string]any) bool {
	if _, ok := got.(map[string]any); !ok {
		return exact(got, k)
	}
	g := fields(got)
	return pupukDivisions(g, k["divisions"]) && strings.TrimPrefix(str(g, "street"), str(g, "county")) == str(k, "detail")
}

// pupukDivisions compares the province, city and county pupuk/addr v0.0.3 gives with the expected divisions. It
// names a municipality as province by its short name (北京) and as city by its full name, so a name counts if it
// starts the expected one and a municipality's city is the province.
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
	return same(str(g, "province"), want["province"]) && same(str(g, "city"), city) && str(g, "county") == want["county"]
}

func pupukContacts(c map[string]any) any {
	a := addr.Smart(cases.Value(c))
	return map[string]any{"name": a.Name, "mobile": a.Mobile, "province": a.Province, "city": a.City, "county": a.Region}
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
