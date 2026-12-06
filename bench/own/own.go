package own

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/identifier/v3"

	"github.com/ZhijieGears/address"
	"github.com/ZhijieGears/address/gen"

	"github.com/ZhijieGears/address/bench/cases"
)

var gear = sync.OnceValue(func() *address.Gear {
	cache, err := os.UserCacheDir()
	if err != nil {
		panic(err)
	}
	dir := filepath.Join(cache, "gears", "load", "address")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	for _, m := range [][]byte{address.Manifest, identifier.Manifest} {
		if err := datapack.Install(dir, m); err != nil {
			panic(err)
		}
	}
	g, _, err := address.New(dir, gearkit.LoadModes()["lazy"])
	if err != nil {
		panic(err)
	}
	return g
})

func date(c map[string]any) gen.OptDate {
	t, err := time.Parse(time.DateOnly, cases.Param(c, "date"))
	if err != nil {
		return gen.OptDate{}
	}
	return gen.NewOptDate(t)
}

func LookupDivision(c map[string]any) *gen.DivisionResult {
	req := &gen.DivisionLookupRequest{Country: gen.DivisionCountry(cases.Param(c, "country")), Date: date(c), Values: []string{cases.Value(c)}}
	if k := cases.Param(c, "key"); k != "" {
		req.Key = gen.NewOptDivisionLookupRequestKey(gen.DivisionLookupRequestKey(k))
	}
	if l := cases.Param(c, "level"); l != "" {
		req.Level = gen.NewOptLevel(gen.Level(l))
	}
	out, err := gear().LookupDivisions(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}

func CheckPostalCode(c map[string]any) *gen.PostalCheckResult {
	req := &gen.PostalCheckRequest{Country: cases.Param(c, "country"), Values: []string{cases.Value(c)}}
	if s := cases.Param(c, "subdivision"); s != "" {
		req.Subdivision = gen.NewOptString(s)
	}
	out, err := gear().CheckPostalCodes(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}

func LookupPostalCode(c map[string]any) *gen.PostalLookupResult {
	out, err := gear().LookupPostalCodes(context.Background(), &gen.PostalLookupRequest{
		Country: gen.PostalLookupRequestCountry(cases.Param(c, "country")), Values: []string{cases.Value(c)},
	})
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}

func ParseAddress(c map[string]any) *gen.ParsedAddress {
	out, err := gear().ParseAddresses(context.Background(), &gen.ParseRequest{
		Country: gen.DivisionCountry(cases.Param(c, "country")), Date: date(c), Values: []string{cases.Value(c)},
	})
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}

func ExtractContact(c map[string]any) *gen.ContactResult {
	out, err := gear().ExtractContacts(context.Background(), &gen.ContactRequest{
		Country: gen.DivisionCountry(cases.Param(c, "country")), Date: date(c), Values: []string{cases.Value(c)},
	})
	if err != nil {
		panic(err)
	}
	return &out.Results[0]
}
