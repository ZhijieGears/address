package ownpostalformat

import (
	"context"

	"github.com/ZhijieGears/address/gen"

	"github.com/ZhijieGears/address/bench/adapt/owngear"
	"github.com/ZhijieGears/address/bench/cases"
)

func Prepare(c map[string]any) any {
	req := &gen.PostalCheckRequest{Country: cases.Param(c, "country"), Values: []string{cases.Value(c)}}
	if s := cases.Param(c, "subdivision"); s != "" {
		req.Subdivision = gen.NewOptString(s)
	}
	return req
}

func Run(in any) any {
	req, _ := in.(*gen.PostalCheckRequest)
	out, err := owngear.Gear().CheckPostalCodes(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}
