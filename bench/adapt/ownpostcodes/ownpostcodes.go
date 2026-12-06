package ownpostcodes

import (
	"context"

	"github.com/ZhijieGears/address/gen"

	"github.com/ZhijieGears/address/bench/adapt/owngear"
	"github.com/ZhijieGears/address/bench/cases"
)

func Prepare(c map[string]any) any {
	return &gen.PostalLookupRequest{Country: gen.PostalLookupRequestCountry(cases.Param(c, "country")), Values: []string{cases.Value(c)}}
}

func Run(in any) any {
	req, _ := in.(*gen.PostalLookupRequest)
	out, err := owngear.Gear().LookupPostalCodes(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}
