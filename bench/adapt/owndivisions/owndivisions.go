package owndivisions

import (
	"context"

	"github.com/ZhijieGears/address/gen"

	"github.com/ZhijieGears/address/bench/adapt/owngear"
	"github.com/ZhijieGears/address/bench/cases"
)

func Prepare(c map[string]any) any {
	req := &gen.DivisionLookupRequest{Country: gen.DivisionCountry(cases.Param(c, "country")), Date: owngear.Date(c), Values: []string{cases.Value(c)}}
	if k := cases.Param(c, "key"); k != "" {
		req.Key = gen.NewOptDivisionLookupRequestKey(gen.DivisionLookupRequestKey(k))
	}
	if l := cases.Param(c, "level"); l != "" {
		req.Level = gen.NewOptLevel(gen.Level(l))
	}
	return req
}

func Run(in any) any {
	req, _ := in.(*gen.DivisionLookupRequest)
	out, err := owngear.Gear().LookupDivisions(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}
