package owncontacts

import (
	"context"

	"github.com/ZhijieGears/address/gen"

	"github.com/ZhijieGears/address/bench/adapt/owngear"
	"github.com/ZhijieGears/address/bench/cases"
)

func Prepare(c map[string]any) any {
	return &gen.ContactRequest{Country: gen.DivisionCountry(cases.Param(c, "country")), Date: owngear.Date(c), Values: []string{cases.Value(c)}}
}

func Run(in any) any {
	req, _ := in.(*gen.ContactRequest)
	out, err := owngear.Gear().ExtractContacts(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}
