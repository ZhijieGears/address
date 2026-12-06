package address

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/identifier/v3"
	identifiergen "github.com/ZhijieGears/identifier/v3/gen"

	"github.com/ZhijieGears/address/gen"
	"github.com/ZhijieGears/address/ops"
)

//go:embed gear.yaml
var Manifest []byte

// loaded is what a load unit built from a data package, or datapack.ErrMissing when the package is not installed:
// an operation that needs it answers gear.data_missing, the others work (launchpad docs/platform/gears.md section 3.3).
type loaded[T any] struct {
	v       T
	missing error
}

type Gear struct {
	now       func() time.Time
	data      *datapack.Set
	divisions map[string]func() (loaded[*ops.Divisions], error)
	postcodes map[string]func() (loaded[*datapack.Pack], error)
	formats   func() (loaded[*ops.PostalFormats], error)
	phones    func() (*identifier.Gear, error)
	contacts  func() (*ops.ContactRules, error)
}

var _ gen.Handler = (*Gear)(nil)

func unit[T any](units *gearkit.Units, data *datapack.Set, name string, build func(*datapack.Pack) (T, error)) func() (loaded[T], error) {
	return gearkit.Unit(units, name, func() (loaded[T], error) {
		p, err := data.Get(name)
		if errors.Is(err, datapack.ErrMissing) {
			return loaded[T]{missing: err}, nil
		}
		if err != nil {
			return loaded[T]{}, err
		}
		v, err := build(p)
		return loaded[T]{v: v}, err
	})
}

// New opens the Gear on a data directory. Its load units (launchpad docs/platform/performance.md section 2) are the
// data packages: each country's divisions with the indexes derived from them, each country's postal codes, and
// the postal code formats compiled from postalformat; the rules of extractContacts; and the identifier Gear (gear.yaml needs, launchpad
// docs/platform/gears.md section 2.2) opened on the same directory, whose phonemeta package the setup installs
// with this Gear's; all at start-up unless the config makes them lazy.
func New(dataDir string, c gearkit.Config) (*Gear, *gearkit.Units, error) {
	units := gearkit.NewUnits(c)
	data, err := units.Data(dataDir, Manifest)
	if err != nil {
		return nil, nil, err
	}
	g := &Gear{
		now: time.Now, data: data,
		divisions: map[string]func() (loaded[*ops.Divisions], error){},
		postcodes: map[string]func() (loaded[*datapack.Pack], error){},
	}
	m, err := datapack.ParseManifest(Manifest)
	if err != nil {
		return nil, nil, err
	}
	for _, d := range m.Data {
		switch {
		case strings.HasPrefix(d.Name, datapack.CountryPackage("divisions", "")):
			cc := strings.TrimPrefix(d.Name, datapack.CountryPackage("divisions", ""))
			g.divisions[cc] = unit(units, data, d.Name, func(p *datapack.Pack) (*ops.Divisions, error) {
				return ops.NewDivisions(cc, p), nil
			})
		case strings.HasPrefix(d.Name, datapack.CountryPackage("postcodes", "")):
			cc := strings.TrimPrefix(d.Name, datapack.CountryPackage("postcodes", ""))
			g.postcodes[cc] = unit(units, data, d.Name, func(p *datapack.Pack) (*datapack.Pack, error) { return p, nil })
		case d.Name == "postalformat":
			g.formats = unit(units, data, d.Name, ops.NewPostalFormats)
		}
	}
	g.contacts = gearkit.Unit(units, "contacts", func() (*ops.ContactRules, error) { return ops.NewContactRules(), nil })
	g.phones = gearkit.Unit(units, "identifier", func() (*identifier.Gear, error) {
		id, _, err := identifier.New(dataDir, c)
		return id, err
	})
	if err := units.Start(); err != nil {
		return nil, nil, err
	}
	return g, units, nil
}

func Open(dataDir string, c gearkit.Config) (http.Handler, error) {
	g, _, err := New(dataDir, c)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

func Handler(g *Gear) (http.Handler, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}

type requestError struct {
	code   string
	detail string
}

func (e *requestError) Error() string { return e.detail }

func get[T any](load func() (loaded[T], error)) (T, error) {
	l, err := load()
	if err != nil {
		return l.v, err
	}
	return l.v, l.missing
}

func (g *Gear) countryDivisions(country gen.DivisionCountry, level gen.OptLevel) (*ops.Divisions, error) {
	load, ok := g.divisions[string(country)]
	if !ok {
		return nil, &requestError{"address.unknown_country", fmt.Sprintf("no divisions for country %s", country)}
	}
	if level.Set && !slices.Contains(ops.Levels(string(country)), string(level.Value)) {
		return nil, &requestError{"address.unknown_level", fmt.Sprintf("country %s has no level %s", country, level.Value)}
	}
	return get(load)
}

func (g *Gear) day(d gen.OptDate) int64 { return datapack.Day(d.Or(g.now())) }

func (g *Gear) LookupDivisions(_ context.Context, req *gen.DivisionLookupRequest) (*gen.LookupDivisionsOK, error) {
	d, err := g.countryDivisions(req.Country, req.Level)
	if err != nil {
		return nil, err
	}
	key := string(req.Key.Or(gen.DivisionLookupRequestKeyNational))
	day := g.day(req.Date)
	out := &gen.LookupDivisionsOK{Country: string(req.Country), Version: d.Pack.Meta.Version, Results: make([]gen.DivisionResult, len(req.Values))}
	for i, v := range req.Values {
		out.Results[i] = d.Lookup(key, string(req.Level.Value), v, day)
	}
	return out, nil
}

func (g *Gear) ListDivisions(_ context.Context, req *gen.DivisionListRequest) (*gen.ListDivisionsOK, error) {
	for _, q := range req.Queries {
		if _, err := g.countryDivisions(req.Country, q.Level); err != nil {
			return nil, err
		}
	}
	d, err := g.countryDivisions(req.Country, gen.OptLevel{})
	if err != nil {
		return nil, err
	}
	day := g.day(req.Date)
	out := &gen.ListDivisionsOK{Country: string(req.Country), Version: d.Pack.Meta.Version, Results: make([]gen.DivisionListResult, len(req.Queries))}
	for i, q := range req.Queries {
		out.Results[i] = d.List(strings.TrimSpace(q.Parent.Value), string(q.Level.Value), day)
	}
	return out, nil
}

func (g *Gear) ParseAddresses(_ context.Context, req *gen.ParseRequest) (*gen.ParseAddressesOK, error) {
	d, err := g.countryDivisions(req.Country, gen.OptLevel{})
	if err != nil {
		return nil, err
	}
	day := g.day(req.Date)
	out := &gen.ParseAddressesOK{Country: string(req.Country), Version: d.Pack.Meta.Version, Results: make([]gen.ParsedAddress, len(req.Values))}
	for i, v := range req.Values {
		out.Results[i] = d.Parse(v, day)
	}
	return out, nil
}

// phoneBatch is the maxItems of identifier's checkPhone values (identifier v3.3.0 contract/openapi.yaml).
const phoneBatch = 1000

func (g *Gear) ExtractContacts(ctx context.Context, req *gen.ContactRequest) (*gen.ExtractContactsOK, error) {
	d, err := g.countryDivisions(req.Country, gen.OptLevel{})
	if err != nil {
		return nil, err
	}
	rules, err := g.contacts()
	if err != nil {
		return nil, err
	}
	texts := make([]ops.ContactText, len(req.Values))
	var values []string
	for i, v := range req.Values {
		texts[i] = rules.Text(v)
		values = append(values, texts[i].Texts()...)
	}
	phones := make([]ops.Phone, 0, len(values))
	if len(values) > 0 {
		id, err := g.phones()
		if err != nil {
			return nil, err
		}
		for chunk := range slices.Chunk(values, phoneBatch) {
			res, err := id.CheckPhone(ctx, &identifiergen.PhoneCheckRequest{Country: identifiergen.NewOptString(string(req.Country)), Values: chunk})
			if err != nil {
				return nil, err
			}
			for _, r := range res.Results {
				phones = append(phones, ops.Phone{Valid: r.Valid, Normalized: r.Normalized.Value, Type: string(r.Type.Value)})
			}
		}
	}
	day := g.day(req.Date)
	out := &gen.ExtractContactsOK{Country: string(req.Country), Version: d.Pack.Meta.Version, Results: make([]gen.ContactResult, len(req.Values))}
	for i, t := range texts {
		n := len(t.Texts())
		out.Results[i] = d.Extract(rules, t, phones[:n], day)
		phones = phones[n:]
	}
	return out, nil
}

func (g *Gear) CheckPostalCodes(_ context.Context, req *gen.PostalCheckRequest) (*gen.CheckPostalCodesOK, error) {
	f, err := get(g.formats)
	if err != nil {
		return nil, err
	}
	if !f.Has(req.Country) {
		return nil, &requestError{"address.unknown_country", fmt.Sprintf("no postal code format for country %s", req.Country)}
	}
	out := &gen.CheckPostalCodesOK{Version: f.Pack.Meta.Version, Results: make([]gen.PostalCheckResult, len(req.Values))}
	for i, v := range req.Values {
		out.Results[i] = f.Check(req.Country, strings.TrimSpace(req.Subdivision.Value), v)
	}
	return out, nil
}

func (g *Gear) LookupPostalCodes(_ context.Context, req *gen.PostalLookupRequest) (*gen.LookupPostalCodesOK, error) {
	load, ok := g.postcodes[string(req.Country)]
	if !ok {
		return nil, &requestError{"address.unknown_country", fmt.Sprintf("no postal codes for country %s", req.Country)}
	}
	p, err := get(load)
	if err != nil {
		return nil, err
	}
	out := &gen.LookupPostalCodesOK{Country: string(req.Country), Version: p.Meta.Version, Results: make([]gen.PostalLookupResult, len(req.Values))}
	for i, v := range req.Values {
		if out.Results[i], err = ops.LookupPostal(p, v); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	var p gearkit.Problem
	if re, ok := errors.AsType[*requestError](err); ok {
		p = gearkit.Problem{Status: http.StatusBadRequest, Code: re.code, Detail: re.detail}
	} else {
		p = gearkit.ProblemFor(ctx, err)
	}
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}
