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

// Run validates the address: of the errors Boostport/address v0.15.2 may give, only ErrInvalidPostCode concerns the check.
func Run(in any) any {
	a, _ := in.(address.Address)
	if errors.Is(address.Validate(a), address.ErrInvalidPostCode) {
		return map[string]any{"status": "invalid"}
	}
	return map[string]any{"status": "valid"}
}
