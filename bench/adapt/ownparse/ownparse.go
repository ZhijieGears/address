package ownparse

import (
	"context"

	"github.com/ZhijieGears/address/gen"

	"github.com/ZhijieGears/address/bench/adapt/owngear"
	"github.com/ZhijieGears/address/bench/cases"
)

func Prepare(c map[string]any) any {
	return &gen.ParseRequest{Country: gen.DivisionCountry(cases.Param(c, "country")), Date: owngear.Date(c), Values: []string{cases.Value(c)}}
}

func Run(in any) any {
	req, _ := in.(*gen.ParseRequest)
	out, err := owngear.Gear().ParseAddresses(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}
