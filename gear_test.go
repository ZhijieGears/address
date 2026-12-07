package address

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/identifier/v3"
	"go.yaml.in/yaml/v4"

	"github.com/ZhijieGears/address/gen"
	"github.com/ZhijieGears/address/internal/casejson"
)

// installed installs this Gear's data in one directory and identifier's (gear.yaml needs) in its own, as setup
// does (.gears/data/<Gear>, launchpad docs/platform/gears.md section 3.3), and gives c with the needs chain's
// directories.
func installed(t *testing.T, c gearkit.Config) (string, gearkit.Config) {
	t.Helper()
	own, ids := t.TempDir(), t.TempDir()
	for dir, m := range map[string][]byte{own: Manifest, ids: identifier.Manifest} {
		if err := datapack.Install(dir, m); err != nil {
			t.Fatal(err)
		}
	}
	return own, withIdentifier(c, ids)
}

func withIdentifier(c gearkit.Config, dir string) gearkit.Config {
	c.Needs = map[string]gearkit.Needed{"identifier": {Data: dir}}
	return c
}

func serverWith(t *testing.T, dir string, c gearkit.Config) *httptest.Server {
	t.Helper()
	h, err := Open(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(gearkit.Mux(gearkit.Gear{Name: "address", Version: "test", Manifest: Manifest, Handler: h},
		false, slog.New(slog.NewJSONHandler(io.Discard, nil))))
	t.Cleanup(s.Close)
	return s
}

func installedServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir, c := installed(t, gearkit.Config{})
	return serverWith(t, dir, c)
}

func paths(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	path := ""
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "  /") && strings.HasSuffix(line, ":") {
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		} else if id, ok := strings.CutPrefix(strings.TrimSpace(line), "operationId: "); ok {
			out[id] = path
		}
	}
	return out
}

var batch = map[string]struct {
	field string
	item  []string
}{
	"lookupDivisions":   {"values", []string{"value"}},
	"listDivisions":     {"queries", []string{"query"}},
	"checkPostalCodes":  {"values", []string{"value"}},
	"lookupPostalCodes": {"values", []string{"value"}},
	"parseAddresses":    {"values", []string{"value"}},
	"extractContacts":   {"values", []string{"value"}},
}

func item(c map[string]any, keys []string) any {
	if len(keys) == 1 && !strings.Contains(keys[0], ":") {
		return c[keys[0]]
	}
	m := map[string]any{}
	for _, k := range keys {
		from, to, ok := strings.Cut(k, ":")
		if !ok {
			to = from
		}
		m[to] = c[from]
	}
	return m
}

func TestItemTakesTheBatchFields(t *testing.T) {
	c := map[string]any{"a": 1.0, "a_text": "x", "b": true, "params": map[string]any{}}
	for _, k := range []struct {
		keys []string
		want any
	}{
		{[]string{"a"}, 1.0},
		{[]string{"a_text:a"}, map[string]any{"a": "x"}},
		{[]string{"a_text:a", "b"}, map[string]any{"a": "x", "b": true}},
	} {
		if got := item(c, k.keys); !reflect.DeepEqual(got, k.want) {
			t.Errorf("item(%v) = %v, want %v", k.keys, got, k.want)
		}
	}
}

func TestCaseFilesKeepNumberText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "op.json")
	if err := os.WriteFile(path, []byte(`{"operation": "op", "cases": [{"a": 1.10, "b": "1.10"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	f := readCases(t, path)
	if want := []map[string]any{{"a": json.Number("1.10"), "b": "1.10"}}; f.Operation != "op" || !reflect.DeepEqual(f.Cases, want) {
		t.Errorf("got %#v", f)
	}
}

type caseFile struct {
	Operation string           `json:"operation"`
	Echo      []string         `json:"echo"`
	Cases     []map[string]any `json:"cases"`
}

func readCases(t *testing.T, path string) caseFile {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f caseFile
	if err := casejson.Decode(raw, &f); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	for i, c := range f.Cases {
		f.Cases[i] = casejson.ForBuild(c)
	}
	return f
}

func post(url string, body any) (int, string, []byte, error) {
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		return 0, "", nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	out, err := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out, err
}

func TestManifestListsEveryOperation(t *testing.T) {
	if !strings.Contains(string(Manifest), "name: address\n") {
		t.Fatalf("manifest: %s", Manifest)
	}
	for op := range paths(t) {
		if !strings.Contains(string(Manifest), "  "+op+":") {
			t.Errorf("gear.yaml does not list %s", op)
		}
	}
}

func TestServes(t *testing.T) {
	dir, c := installed(t, gearkit.Config{})
	if len(paths(t)) == 0 {
		if _, err := Open(dir, c); err == nil {
			t.Fatal("the Gear starts without any operation in its contract")
		}
		return
	}
	s := serverWith(t, dir, c)
	resp, err := http.Get(s.URL + "/manifest")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if b, _ := io.ReadAll(resp.Body); !bytes.Equal(b, Manifest) {
		t.Errorf("manifest: %s", b)
	}
	code, _, body, err := post(s.URL+"/nope", map[string]any{})
	if err != nil || code != http.StatusNotFound || !strings.Contains(string(body), gearkit.CodeNotFound) {
		t.Errorf("unknown path: %d %s %v", code, body, err)
	}
}

func caseFiles(t *testing.T) (map[string]string, []string) {
	t.Helper()
	paths := paths(t)
	files, _ := filepath.Glob(filepath.Join("tests", "cases", "*.json"))
	if len(files) != len(paths) {
		t.Fatalf("%d case files for %d operations", len(files), len(paths))
	}
	return paths, files
}

// Every case runs with every unit loaded at start-up, the default (launchpad docs/platform/performance.md section 2).
func TestCasesOverHTTP(t *testing.T) {
	paths, files := caseFiles(t)
	if len(files) == 0 {
		return
	}
	dir, c := installed(t, gearkit.Config{})
	s := serverWith(t, dir, c)
	for _, path := range files {
		for _, p := range caseProblems(s, paths, readCases(t, path), limits(t, paths)) {
			t.Error(p)
		}
	}
}

// unitCase names, for every load unit New registers, one case that uses it: the file in tests/cases and the case's
// note (launchpad docs/platform/performance.md section 2: one case per unit).
var unitCase = map[string]struct{ file, note string }{
	"divisions-country-CN": {"lookupDivisions.json", "CN province by national code"},
	"divisions-country-ES": {"lookupDivisions.json", "ES municipality by national code"},
	"postalformat":         {"checkPostalCodes.json", "ES five digits"},
	"postcodes":            {"lookupPostalCodes.json", "ES code serving two places"},
	"contacts":             {"extractContacts.json", "CN name, mobile and address"},
	"identifier":           {"extractContacts.json", "CN name, mobile and address"},
}

// In the lazy mode each unit loads on its first use, and several requests using it first at once are safe
// (launchpad docs/platform/performance.md section 2); gearcheck -race runs this under the race detector in CI.
func TestLazyUnitsLoadOnFirstUse(t *testing.T) {
	paths, _ := caseFiles(t)
	dir, lazy := installed(t, gearkit.LoadModes()["lazy"])
	_, units, err := New(dir, lazy)
	if len(paths) == 0 {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range units.Names() {
		if _, ok := unitCase[u]; !ok {
			t.Errorf("load unit %s has no case in unitCase", u)
		}
	}
	for u, c := range unitCase {
		if !slices.Contains(units.Names(), u) {
			t.Errorf("unitCase names %s, which is not a load unit", u)
			continue
		}
		f := readCases(t, filepath.Join("tests", "cases", c.file))
		f.Cases = slices.DeleteFunc(f.Cases, func(k map[string]any) bool { return k["note"] != c.note })
		if len(f.Cases) == 0 {
			t.Errorf("unit %s: no case noted %q in %s", u, c.note, c.file)
			continue
		}
		lim := limits(t, paths)
		t.Run(u, func(t *testing.T) {
			for _, p := range caseProblems(serverWith(t, dir, lazy), paths, f, lim) {
				t.Error(p)
			}
			s := serverWith(t, dir, lazy)
			var wg sync.WaitGroup
			problems := make([][]string, 8)
			for i := range problems {
				wg.Go(func() { problems[i] = caseProblems(s, paths, f, lim) })
			}
			wg.Wait()
			for _, p := range slices.Concat(problems...) {
				t.Error("concurrent first use: " + p)
			}
		})
	}
}

func limits(t *testing.T, paths map[string]string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for op, path := range paths {
		if in := batch[op]; in.field != "" {
			out[op] = maxItems(t, path, in.field)
		}
	}
	return out
}

func caseProblems(s *httptest.Server, paths map[string]string, f caseFile, limits map[string]int) []string {
	in, ok := batch[f.Operation]
	if !ok {
		return []string{fmt.Sprintf("no batch field for %s", f.Operation)}
	}
	if in.field == "" {
		var out []string
		for _, c := range f.Cases {
			code, _, body, err := post(s.URL+paths[f.Operation], c["request"])
			var got map[string]any
			if err != nil || code != http.StatusOK || casejson.Decode(body, &got) != nil {
				out = append(out, fmt.Sprintf("%s: status %d %s %v", f.Operation, code, body, err))
				continue
			}
			if !casejson.Matches(got, c, nil, f.Echo) {
				out = append(out, fmt.Sprintf("%s %v:\n got  %v\n want %v", f.Operation, c["note"], got, casejson.Expected(c, nil, f.Echo)))
			}
		}
		return out
	}
	batches := map[string][]map[string]any{}
	var order []string
	for _, c := range f.Cases {
		key, _ := json.Marshal(c["params"])
		if _, ok := batches[string(key)]; !ok {
			order = append(order, string(key))
		}
		batches[string(key)] = append(batches[string(key)], c)
	}
	var out []string
	for _, key := range order {
		for cases := range slices.Chunk(batches[key], limits[f.Operation]) {
			out = append(out, batchProblems(s, paths[f.Operation], f, key, in.field, in.item, cases)...)
		}
	}
	return out
}

func batchProblems(s *httptest.Server, path string, f caseFile, key, field string, keys []string, cases []map[string]any) []string {
	req := map[string]any{}
	if p, ok := cases[0]["params"].(map[string]any); ok {
		maps.Copy(req, p)
	}
	items := []any{}
	for _, c := range cases {
		items = append(items, item(c, keys))
	}
	req[field] = items
	code, _, body, err := post(s.URL+path, req)
	if err != nil || code != http.StatusOK {
		return []string{fmt.Sprintf("%s: status %d %s %v", f.Operation, code, body, err)}
	}
	var got struct{ Results []map[string]any }
	if err := casejson.Decode(body, &got); err != nil {
		return []string{fmt.Sprintf("%s: %v", f.Operation, err)}
	}
	if len(got.Results) != len(cases) {
		return []string{fmt.Sprintf("%s %s: %d results for %d cases", f.Operation, key, len(got.Results), len(cases))}
	}
	var out []string
	for i, c := range cases {
		if !casejson.Matches(got.Results[i], c, keys, f.Echo) {
			out = append(out, fmt.Sprintf("%s %v %v %v:\n got  %v\n want %v", f.Operation, c["note"], item(c, keys), c["params"], got.Results[i], casejson.Expected(c, keys, f.Echo)))
		}
	}
	return out
}

// Each case says where its expected values come from (launchpad docs/platform/gears.md section 2.4): source is an
// https URL of the outside source, or reference when the reference implementation in tests/make or the vectors
// in tests/sources gave them. Fields the implementation echoes are listed in the file's echo and not compared.
func TestCaseSources(t *testing.T) {
	_, files := caseFiles(t)
	_, errMake := os.Stat(filepath.Join("tests", "make"))
	_, errSources := os.Stat(filepath.Join("tests", "sources"))
	for _, path := range files {
		f := readCases(t, path)
		for i, c := range f.Cases {
			switch src, _ := c["source"].(string); {
			case strings.HasPrefix(src, "https://"):
			case src == "reference" && (errMake == nil || errSources == nil):
			case src == "reference":
				t.Errorf("%s case %d (%v): source reference, but there is no tests/make or tests/sources", path, i, c["note"])
			default:
				t.Errorf("%s case %d (%v): source %q is neither an https URL nor reference", path, i, c["note"], c["source"])
			}
		}
	}
}

// A generator in tests/make writes the case files it makes into the directory it is given, under the names they
// have in tests/; they must equal the committed ones. It never calls the implementation under test (launchpad
// docs/platform/gears.md section 2.4), which would write the implementation's output back as expected values.
func TestGeneratedCasesAreCurrent(t *testing.T) {
	if _, err := os.Stat(filepath.Join("tests", "make")); os.IsNotExist(err) {
		return
	}
	deps, err := exec.Command("go", "list", "-deps", "-test=false", "./tests/make").Output()
	if err != nil {
		t.Fatalf("go list ./tests/make: %v", err)
	}
	const module = "github.com/ZhijieGears/address"
	for _, d := range strings.Fields(string(deps)) {
		if d == module || (strings.HasPrefix(d, module+"/") && !strings.HasPrefix(d, module+"/tests/make") && d != module+"/internal/casejson") {
			t.Errorf("tests/make imports %s: generators do not call the implementation under test", d)
		}
	}
	out := t.TempDir()
	if b, err := exec.Command("go", "run", "./tests/make", out).CombinedOutput(); err != nil {
		t.Fatalf("go run ./tests/make: %v\n%s", err, b)
	}
	made := 0
	err = filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(out, path)
		made++
		want, err := os.ReadFile(filepath.Join("tests", rel))
		got, _ := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("tests/%s differs from what tests/make writes (%v): run go run ./tests/make tests and commit", rel, err)
		}
		return nil
	})
	if err != nil || made == 0 {
		t.Errorf("tests/make wrote no files: %v", err)
	}
}

func maxItems(t *testing.T, path, field string) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	at := func(v any, keys ...string) any {
		for _, k := range keys {
			m, _ := v.(map[string]any)
			v = m[k]
			if r, _ := v.(map[string]any); r != nil {
				if ref, ok := r["$ref"].(string); ok {
					v = doc
					for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
						m, _ := v.(map[string]any)
						v = m[part]
					}
				}
			}
		}
		return v
	}
	n, ok := at(doc, "paths", path, "post", "requestBody", "content", "application/json", "schema", "properties", field, "maxItems").(int)
	if !ok {
		return math.MaxInt
	}
	return n
}

var rejected = []struct {
	name, path string
	body       any
}{
	{"country without divisions", "/divisions/lookup", map[string]any{"country": "FR", "values": []string{"75"}}},
	{"empty batch", "/divisions/lookup", map[string]any{"country": "CN", "values": []string{}}},
	{"unknown key", "/divisions/lookup", map[string]any{"country": "CN", "key": "nuts", "values": []string{"1"}}},
	{"batch too large", "/divisions/list", map[string]any{"country": "ES", "queries": make([]map[string]any, 101)}},
	{"lower-case country", "/postal-codes/check", map[string]any{"country": "es", "values": []string{"28013"}}},
	{"lower-case country of a lookup", "/postal-codes/lookup", map[string]any{"country": "fr", "values": []string{"75001"}}},
	{"address too long", "/addresses/parse", map[string]any{"country": "ES", "values": []string{strings.Repeat("a", 501)}}},
	{"too many texts", "/contacts/extract", map[string]any{"country": "CN", "values": make([]string, 101)}},
}

func TestGearErrors(t *testing.T) {
	s := installedServer(t)
	for _, c := range []struct {
		name, path string
		body       any
		code       string
	}{
		{"level of another country", "/divisions/lookup", map[string]any{"country": "CN", "level": "municipality", "values": []string{"1"}}, "address.unknown_level"},
		{"level of a list query", "/divisions/list", map[string]any{"country": "ES", "queries": []any{map[string]any{"level": "county"}}}, "address.unknown_level"},
	} {
		code, _, body, err := post(s.URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if err != nil || code != http.StatusBadRequest || p["code"] != c.code || p["retryable"] != false {
			t.Errorf("%s: %d %s %v", c.name, code, body, err)
		}
	}
	empty := serverWith(t, t.TempDir(), withIdentifier(gearkit.Config{}, t.TempDir()))
	for path, body := range map[string]any{
		"/divisions/lookup":    map[string]any{"country": "ES", "values": []string{"28"}},
		"/divisions/list":      map[string]any{"country": "CN", "queries": []any{map[string]any{}}},
		"/postal-codes/check":  map[string]any{"country": "ES", "values": []string{"28013"}},
		"/postal-codes/lookup": map[string]any{"country": "ES", "values": []string{"28013"}},
		"/addresses/parse":     map[string]any{"country": "CN", "values": []string{"北京市"}},
		"/contacts/extract":    map[string]any{"country": "CN", "values": []string{"张三 北京市"}},
	} {
		code, _, b, err := post(empty.URL+path, body)
		var p map[string]any
		_ = json.Unmarshal(b, &p)
		if err != nil || code != http.StatusServiceUnavailable || p["code"] != gearkit.CodeDataMissing {
			t.Errorf("%s without data: %d %s %v", path, code, b, err)
		}
	}
	own := t.TempDir()
	if err := datapack.Install(own, Manifest); err != nil {
		t.Fatal(err)
	}
	noPhones := serverWith(t, own, withIdentifier(gearkit.Config{}, t.TempDir()))
	code, _, b, err := post(noPhones.URL+"/contacts/extract", map[string]any{"country": "CN", "values": []string{"张三 北京市"}})
	if err != nil || code != http.StatusOK {
		t.Errorf("text without a phone candidate needs no phone data: %d %s %v", code, b, err)
	}
	code, _, b, err = post(noPhones.URL+"/contacts/extract", map[string]any{"country": "CN", "values": []string{"张三 13800138000"}})
	var p map[string]any
	_ = json.Unmarshal(b, &p)
	if err != nil || code != http.StatusServiceUnavailable || p["code"] != gearkit.CodeDataMissing {
		t.Errorf("phones without identifier's data: %d %s %v", code, b, err)
	}
}

// identifier's data sits in its own directory, as setup installs it (.gears/data/identifier), and reaches address
// through the config's needs (launchpad docs/platform/gears.md section 3.3).
func TestPhonesReadTheNeededGearsDirectory(t *testing.T) {
	s := installedServer(t)
	code, _, b, err := post(s.URL+"/contacts/extract", map[string]any{"country": "CN", "values": []string{"张三 13800138000"}})
	if err != nil || code != http.StatusOK || !strings.Contains(string(b), "+8613800138000") {
		t.Errorf("phones with identifier's data in its own directory: %d %s %v", code, b, err)
	}
	if _, err := Open(t.TempDir(), gearkit.Config{}); err == nil {
		t.Error("the Gear opens without a directory for identifier")
	}
}

func TestDivisionCountriesHaveTheirPackages(t *testing.T) {
	m, err := datapack.ParseManifest(Manifest)
	if err != nil {
		t.Fatal(err)
	}
	var packaged []string
	for _, d := range m.Data {
		if cc, ok := strings.CutPrefix(d.Name, datapack.CountryPackage("divisions", "")); ok {
			packaged = append(packaged, cc)
		}
	}
	var accepted []string
	for _, c := range gen.DivisionCountry("").AllValues() {
		accepted = append(accepted, string(c))
	}
	if !slices.Equal(accepted, packaged) {
		t.Errorf("contract DivisionCountry %v, divisions packages %v", accepted, packaged)
	}
}

func TestRejectedRequests(t *testing.T) {
	server := sync.OnceValue(func() *httptest.Server { return installedServer(t) })
	for _, c := range rejected {
		code, ct, body, err := post(server().URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if err != nil || code != http.StatusBadRequest || ct != "application/problem+json" || p["code"] != gearkit.CodeInvalidRequest || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
}

// An answer carries stale next to the version of the package it read: the source publishes every P1Y (gear.yaml
// updates) and that period has passed since the version date (launchpad docs/platform/gears.md section 3.3). A
// package whose source has no schedule is never stale.
func TestAnswersSayWhenTheDataMayBeStale(t *testing.T) {
	dir, c := installed(t, gearkit.Config{})
	g, _, err := New(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	m, err := datapack.ParseManifest(Manifest)
	if err != nil {
		t.Fatal(err)
	}
	cn := m.Data[slices.IndexFunc(m.Data, func(d datapack.Published) bool { return d.Name == "divisions-country-CN" })]
	retrieved, err := time.Parse("2006.01.02", cn.Version)
	if err != nil || cn.Updates != "P1Y" {
		t.Fatalf("divisions-country-CN version %s, updates %q: want a retrieval date and P1Y", cn.Version, cn.Updates)
	}
	ctx := context.Background()
	date := gen.NewOptDate(retrieved)
	for _, k := range []struct {
		on    time.Time
		stale bool
	}{{retrieved.AddDate(1, 0, -1), false}, {retrieved.AddDate(1, 0, 0), true}} {
		g.now = func() time.Time { return k.on }
		lookup, err := g.LookupDivisions(ctx, &gen.DivisionLookupRequest{Country: "CN", Date: date, Values: []string{"110000"}})
		if err != nil {
			t.Fatal(err)
		}
		list, err := g.ListDivisions(ctx, &gen.DivisionListRequest{Country: "CN", Date: date, Queries: []gen.DivisionListRequestQueriesItem{{}}})
		if err != nil {
			t.Fatal(err)
		}
		parse, err := g.ParseAddresses(ctx, &gen.ParseRequest{Country: "CN", Date: date, Values: []string{"北京市"}})
		if err != nil {
			t.Fatal(err)
		}
		contacts, err := g.ExtractContacts(ctx, &gen.ContactRequest{Country: "CN", Date: date, Values: []string{"北京市"}})
		if err != nil {
			t.Fatal(err)
		}
		check, err := g.CheckPostalCodes(ctx, &gen.PostalCheckRequest{Country: "ES", Values: []string{"28013"}})
		if err != nil {
			t.Fatal(err)
		}
		postal, err := g.LookupPostalCodes(ctx, &gen.PostalLookupRequest{Country: "ES", Values: []string{"28013"}})
		if err != nil {
			t.Fatal(err)
		}
		if got := []bool{lookup.Stale, list.Stale, parse.Stale, contacts.Stale}; !slices.Equal(got, []bool{k.stale, k.stale, k.stale, k.stale}) {
			t.Errorf("on %s: divisions answers stale %v, want %v", k.on.Format(time.DateOnly), got, k.stale)
		}
		if check.Stale || postal.Stale {
			t.Errorf("on %s: postalformat stale %v, postcodes stale %v: their sources publish on no schedule", k.on.Format(time.DateOnly), check.Stale, postal.Stale)
		}
	}
}
