package boostport

import (
	"errors"
	"strings"

	"github.com/Boostport/address"

	"github.com/ZhijieGears/address/bench/cases"
)

func Prepare(c map[string]any) any {
	opts := []func(*address.Address){address.WithCountry(cases.Param(c, "country")), address.WithPostCode(cases.Normalized(c))}
	if _, area, ok := strings.Cut(cases.Param(c, "subdivision"), "-"); ok {
		opts = append(opts, address.WithAdministrativeArea(area))
	}
	return address.New(opts...)
}

// Run validates the address: of the errors Boostport/address v0.15.2 may give, only ErrInvalidPostCode concerns the
// check. Its Validate accepts any code of a country whose metadata has no postal code expression (AE, or a code
// that is no country), so a country without one answers no_postal_codes, read from its GetCountry.
func Run(in any) any {
	a, _ := in.(address.Address)
	if address.GetCountry(a.Country).PostCodeRegex.Regex == "" {
		return map[string]any{"status": "no_postal_codes"}
	}
	if errors.Is(address.Validate(a), address.ErrInvalidPostCode) {
		return map[string]any{"status": "invalid"}
	}
	return map[string]any{"status": "valid"}
}
