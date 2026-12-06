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
	apc "github.com/ChrisMuir/address-parse-china"
	"github.com/TerraTech/zipcodes/v2"
	bojanz "github.com/bojanz/address"
	"github.com/issue9/cnregion/v2"
	cnregiondata "github.com/issue9/cnregion/v2/data"
	"github.com/matriphe/postcode"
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
				{Name: "matriphe/postcode", Footprint: "matriphe", Run: matripheCheck, Same: true},
			},
			Check: postalCheck,
		},
		{
			Name: "邮政编码查询", File: "lookupPostalCodes.json", Input: []string{"value"},
			Candidates: []Candidate{
				{Name: Own, Footprint: "own-postcodes", Run: func(c map[string]any) any { return own.LookupPostalCode(c) }},
				{Name: "TerraTech/zipcodes", Footprint: "terratech", Run: terratechLookup, Same: true},
			},
			Check: postcodeCheck,
		},
		{
			Name: "地址解析：中国", File: "parseAddresses.json", Select: country("CN"), Input: []string{"value"},
			Candidates: []Candidate{
				{Name: Own, Footprint: "own-parse-cn", Run: parse},
				{Name: "pupuk/addr", Footprint: "pupuk-addr", Run: pupukParse, Same: true},
				{Name: "ChrisMuir/address-parse-china", Footprint: "chrismuir", Run: chrisMuirParse, Same: true},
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

func chrisMuirParse(c map[string]any) any {
	l := apc.GeoLocate([]string{cases.Value(c)})[0]
	return map[string]any{"province": l.Province, "city": l.City, "county": l.County}
}

var matripheRules sync.Map

// matripheCheck checks the code with the country's rule of matriphe/postcode v0.1.2 (one Postcode per country, made
// once as a caller would keep it); it has no rules per subdivision.
func matripheCheck(c map[string]any) any {
	cc := cases.Param(c, "country")
	v, ok := matripheRules.Load(cc)
	if !ok {
		p, err := postcode.In(cc)
		if err != nil {
			return map[string]any{"status": "no_postal_codes"}
		}
		v, _ = matripheRules.LoadOrStore(cc, p)
	}
	if p, _ := v.(*postcode.Postcode); p.IsValid(normalized(c)) {
		return map[string]any{"status": "valid"}
	}
	return map[string]any{"status": "invalid"}
}

// terratechData loads TerraTech/zipcodes v2.1.0 from the GeoNames files the Gear's postcodes table is built from
// (data/postcodes/sources), one dataset per country as its NewByCountry reads them.
var terratechData = sync.OnceValue(func() map[string]zipcodes.Zipcodes {
	out := map[string]zipcodes.Zipcodes{}
	for _, cc := range []string{"CN", "ES"} {
		z, err := zipcodes.NewByCountry(geonamesFile(cc), cc)
		if err != nil {
			panic(err)
		}
		out[cc] = z
	}
	return out
})

func terratechLookup(c map[string]any) any {
	l, err := terratechData()[cases.Param(c, "country")].Lookup(normalized(c))
	if errors.Is(err, zipcodes.ErrZipcodeNotFound) {
		return map[string]any{"status": "unknown", "names": []string{}}
	}
	names := []string{}
	for _, p := range l {
		names = append(names, p.PlaceName)
	}
	return map[string]any{"status": "found", "names": names}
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

func geonamesFile(cc string) string {
	p, err := cases.GeonamesFile(cases.Root(), cc)
	if err != nil {
		panic(err)
	}
	return p
}
