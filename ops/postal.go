package ops

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/address/gen"
)

// PostalFormats reads the postalformat package in place (launchpad docs/platform/gears.md section 3.3: a whole
// package builds no index of its own at load) and compiles a country's or subdivision's expression on its first
// use.
type PostalFormats struct {
	Pack     *datapack.Pack
	compiled sync.Map
}

type compiled struct {
	re    *regexp.Regexp
	found bool
	err   error
}

func NewPostalFormats(p *datapack.Pack) *PostalFormats { return &PostalFormats{Pack: p} }

// format is the expression of a country (index country) or of a subdivision's prefixes (index iso); found is
// false when the package has no row for it, re nil when the row has no expression.
func (f *PostalFormats) format(index, key string) (*regexp.Regexp, bool, error) {
	if c, ok := f.compiled.Load(index + ":" + key); ok {
		c := c.(compiled)
		return c.re, c.found, c.err
	}
	var buf [1]int
	c := compiled{}
	if rows := f.Pack.Find(index, key, buf[:0]); len(rows) > 0 {
		c.found = true
		if zip := f.Pack.Value(rows[0], "zip"); zip != "" {
			anchor := `^(?:` + zip + `)$`
			if index == "iso" {
				anchor = `^(?:` + zip + `)`
			}
			if c.re, c.err = regexp.Compile(anchor); c.err != nil {
				c.err = fmt.Errorf("postalformat %s %s: %w", index, key, c.err)
			}
		}
	}
	f.compiled.Store(index+":"+key, c)
	return c.re, c.found, c.err
}

func normalizePostal(v string) string { return strings.ToUpper(strings.Join(strings.Fields(v), " ")) }

func (f *PostalFormats) Check(country, subdivision, value string) (gen.PostalCheckResult, error) {
	out := gen.PostalCheckResult{}
	re, found, err := f.format("country", country)
	switch {
	case err != nil:
		return out, err
	case !found:
		out.Status = gen.PostalCheckResultStatusNoCountryData
		return out, nil
	case re == nil:
		out.Status = gen.PostalCheckResultStatusNoPostalCodes
		return out, nil
	}
	n := normalizePostal(value)
	out.Normalized = gen.NewOptString(n)
	if !re.MatchString(n) {
		out.Status = gen.PostalCheckResultStatusMalformed
		return out, nil
	}
	out.Status = gen.PostalCheckResultStatusValid
	if !strings.HasPrefix(subdivision, country+"-") {
		return out, nil
	}
	prefix, _, err := f.format("iso", subdivision)
	if err != nil {
		return out, err
	}
	if prefix != nil && !prefix.MatchString(n) {
		out.Status = gen.PostalCheckResultStatusNotInSubdivision
	}
	return out, nil
}

// PostcodeKey is the key of a postal code of a country in the postcodes package's code index.
func PostcodeKey(country, code string) string { return country + ":" + code }

// Postcodes reads the postcodes package in place: a row per country it holds and one per postal code of each.
type Postcodes struct{ Pack *datapack.Pack }

func (p Postcodes) LookupPostal(country, value string) (gen.PostalLookupResult, error) {
	out := gen.PostalLookupResult{Status: gen.PostalLookupResultStatusUnknown, Places: []gen.PostalPlace{}}
	var buf [1]int
	if len(p.Pack.Find("country", country, buf[:0])) == 0 {
		out.Status = gen.PostalLookupResultStatusNoCountryData
		return out, nil
	}
	rows := p.Pack.Find("code", PostcodeKey(country, normalizePostal(value)), buf[:0])
	if len(rows) == 0 {
		return out, nil
	}
	var places [][]string
	if err := json.Unmarshal([]byte(p.Pack.Value(rows[0], "places")), &places); err != nil {
		return out, fmt.Errorf("postcodes package: %w", err)
	}
	out.Status = gen.PostalLookupResultStatusFound
	for _, pl := range places {
		if len(pl) != 9 {
			return out, fmt.Errorf("postcodes package: place %v", pl)
		}
		place := gen.PostalPlace{Name: pl[0], Admin: []gen.PostalPlaceAdminItem{}}
		for i := 1; i < 7; i += 2 {
			if pl[i] != "" || pl[i+1] != "" {
				place.Admin = append(place.Admin, gen.PostalPlaceAdminItem{Code: pl[i], Name: pl[i+1]})
			}
		}
		if lat, err := strconv.ParseFloat(pl[7], 64); err == nil {
			place.Latitude = gen.NewOptFloat64(lat)
		}
		if lon, err := strconv.ParseFloat(pl[8], 64); err == nil {
			place.Longitude = gen.NewOptFloat64(lon)
		}
		out.Places = append(out.Places, place)
	}
	return out, nil
}
