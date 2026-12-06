package bojanz

import (
	"github.com/bojanz/address"

	"github.com/ZhijieGears/address/bench/cases"
)

type input struct{ country, code string }

func Prepare(c map[string]any) any {
	return input{cases.Param(c, "country"), cases.Normalized(c)}
}

// Run checks the code against the country's pattern; bojanz/address v1.4.2 has no pattern per subdivision.
func Run(a any) any {
	in, _ := a.(input)
	f := address.GetFormat(in.country)
	if f.PostalCodePattern == "" {
		return map[string]any{"status": "no_postal_codes"}
	}
	if f.CheckPostalCode(in.code) {
		return map[string]any{"status": "valid"}
	}
	return map[string]any{"status": "invalid"}
}
