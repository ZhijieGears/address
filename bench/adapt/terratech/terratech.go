package terratech

import (
	"errors"
	"sync"

	"github.com/TerraTech/zipcodes/v2"

	"github.com/ZhijieGears/address/bench/cases"
)

// data loads TerraTech/zipcodes v2.1.0 from the GeoNames files the Gear's postcodes table is built from
// (data/postcodes/sources), one dataset per country as its NewByCountry reads them.
var data = sync.OnceValue(func() map[string]zipcodes.Zipcodes {
	out := map[string]zipcodes.Zipcodes{}
	for _, cc := range []string{"CN", "ES"} {
		path, err := cases.GeonamesFile(cases.Root(), cc)
		if err != nil {
			panic(err)
		}
		z, err := zipcodes.NewByCountry(path, cc)
		if err != nil {
			panic(err)
		}
		out[cc] = z
	}
	return out
})

type input struct{ country, code string }

func Prepare(c map[string]any) any {
	return input{cases.Param(c, "country"), cases.Normalized(c)}
}

// Run gives TerraTech/zipcodes v2.1.0's places in the contract's shape: it keeps GeoNames' place name, first
// admin code and name and the coordinates (its ZipCodeLocation), so a place's admin holds the first level only.
func Run(a any) any {
	in, _ := a.(input)
	z, ok := data()[in.country]
	if !ok {
		return map[string]any{"status": "no_country_data", "places": []any{}}
	}
	l, err := z.Lookup(in.code)
	if errors.Is(err, zipcodes.ErrZipcodeNotFound) {
		return map[string]any{"status": "unknown", "places": []any{}}
	}
	places := []any{}
	for _, p := range l {
		places = append(places, map[string]any{
			"name": p.PlaceName, "admin": []any{map[string]any{"code": p.StateCode, "name": p.AdminName}},
			"latitude": p.Lat, "longitude": p.Lon,
		})
	}
	return map[string]any{"status": "found", "places": places}
}
