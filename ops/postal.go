package ops

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/address/gen"
)

// PostalFormats are the postal code formats of the postalformat package (data.PostalFormatColumns), compiled when
// its load unit loads.
type PostalFormats struct {
	Pack      *datapack.Pack
	countries map[string]*regexp.Regexp // nil: no postal codes
	prefixes  map[string]*regexp.Regexp
}

func NewPostalFormats(p *datapack.Pack) (*PostalFormats, error) {
	f := &PostalFormats{Pack: p, countries: map[string]*regexp.Regexp{}, prefixes: map[string]*regexp.Regexp{}}
	for r := range p.Rows() {
		zip := p.Value(r, "zip")
		var re *regexp.Regexp
		if zip != "" {
			var err error
			anchor := `^(?:` + zip + `)$`
			if p.Value(r, "iso") != "" {
				anchor = `^(?:` + zip + `)`
			}
			if re, err = regexp.Compile(anchor); err != nil {
				return nil, fmt.Errorf("postalformat row %d: %w", r, err)
			}
		}
		if c := p.Value(r, "country"); c != "" {
			f.countries[c] = re
		} else if re != nil {
			f.prefixes[p.Value(r, "iso")] = re
		}
	}
	return f, nil
}

func (f *PostalFormats) Has(country string) bool {
	_, ok := f.countries[country]
	return ok
}

// normalizePostal trims, upper-cases and makes runs of spaces one (contract/openapi.yaml checkPostalCodes).
func normalizePostal(v string) string { return strings.ToUpper(strings.Join(strings.Fields(v), " ")) }

// Check answers one value of checkPostalCodes; country must be one Has reports.
func (f *PostalFormats) Check(country, subdivision, value string) gen.PostalCheckResult {
	out := gen.PostalCheckResult{}
	re := f.countries[country]
	if re == nil {
		out.Status = gen.PostalCheckResultStatusNoPostalCodes
		return out
	}
	n := normalizePostal(value)
	out.Normalized = gen.NewOptString(n)
	switch prefix := f.prefixes[subdivision]; {
	case !re.MatchString(n):
		out.Status = gen.PostalCheckResultStatusMalformed
	case prefix != nil && strings.HasPrefix(subdivision, country+"-") && !prefix.MatchString(n):
		out.Status = gen.PostalCheckResultStatusNotInSubdivision
	default:
		out.Status = gen.PostalCheckResultStatusValid
	}
	return out
}

// LookupPostal answers one value of lookupPostalCodes from a country's postcodes package (data.PostcodeColumns).
func LookupPostal(p *datapack.Pack, value string) (gen.PostalLookupResult, error) {
	out := gen.PostalLookupResult{Status: gen.PostalLookupResultStatusUnknown, Places: []gen.PostalPlace{}}
	var buf [2]int
	rows := p.Find("code", normalizePostal(value), buf[:0])
	if len(rows) == 0 {
		return out, nil
	}
	var places [][]string
	if err := json.Unmarshal([]byte(p.Value(rows[0], "places")), &places); err != nil {
		return out, fmt.Errorf("postal code package %s: %w", p.Meta.Name, err)
	}
	out.Status = gen.PostalLookupResultStatusFound
	for _, pl := range places {
		if len(pl) != 9 {
			return out, fmt.Errorf("postal code package %s: place %v", p.Meta.Name, pl)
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
