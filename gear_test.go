package address

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/identifier/v3"
	"go.yaml.in/yaml/v4"

	"github.com/ZhijieGears/address/internal/casejson"
)

func dataDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, m := range [][]byte{Manifest, identifier.Manifest} {
		if err := datapack.Install(dir, m); err != nil {
			t.Fatal(err)
		}
	}
	return dir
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

func results(c map[string]any, keys []string) map[string]any {
	r := map[string]any{}
	for k, v := range c {
		if k != "params" && k != "note" && !slices.ContainsFunc(keys, func(key string) bool { return strings.Split(key, ":")[0] == k }) {
			r[k] = v
		}
	}
	return r
}

type caseFile struct {
	Operation string           `json:"operation"`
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
	return f
}

func post(t *testing.T, url string, body any) (int, string, []byte) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out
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
	dir := dataDir(t)
	if len(paths(t)) == 0 {
		if _, err := Open(dir, gearkit.Config{}); err == nil {
			t.Fatal("the Gear starts without any operation in its contract")
		}
		return
	}
	s := serverWith(t, dir, gearkit.Config{})
	resp, err := http.Get(s.URL + "/manifest")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if b, _ := io.ReadAll(resp.Body); !bytes.Equal(b, Manifest) {
		t.Errorf("manifest: %s", b)
	}
	code, _, body := post(t, s.URL+"/nope", map[string]any{})
	if code != http.StatusNotFound || !strings.Contains(string(body), gearkit.CodeNotFound) {
		t.Errorf("unknown path: %d %s", code, body)
	}
}

func TestCasesOverHTTP(t *testing.T) {
	paths := paths(t)
	files, _ := filepath.Glob(filepath.Join("tests", "cases", "*.json"))
	if len(files) != len(paths) {
		t.Fatalf("%d case files for %d operations", len(files), len(paths))
	}
	if len(files) == 0 {
		return
	}
	dir := dataDir(t)
	for mode, c := range gearkit.LoadModes() {
		t.Run(mode, func(t *testing.T) { casesOverHTTP(t, serverWith(t, dir, c), paths, files) })
	}
}

func casesOverHTTP(t *testing.T, s *httptest.Server, paths map[string]string, files []string) {
	for _, path := range files {
		f := readCases(t, path)
		in, ok := batch[f.Operation]
		if !ok {
			t.Fatalf("%s: no batch field for %s", path, f.Operation)
		}
		if in.field == "" {
			for _, c := range f.Cases {
				code, _, body := post(t, s.URL+paths[f.Operation], c["request"])
				var got map[string]any
				if code != http.StatusOK || casejson.Decode(body, &got) != nil {
					t.Fatalf("%s: status %d %s", f.Operation, code, body)
				}
				want := maps.Clone(c)
				delete(want, "request")
				delete(want, "note")
				if !casejson.Same(got, want) {
					t.Errorf("%s %v:\n got  %v\n want %v", f.Operation, c["note"], got, want)
				}
			}
			continue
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
		limit := maxItems(t, paths[f.Operation], in.field)
		for _, key := range order {
			for cases := range slices.Chunk(batches[key], limit) {
				postBatch(t, s, paths[f.Operation], f.Operation, key, in.field, in.item, cases)
			}
		}
	}
}

func postBatch(t *testing.T, s *httptest.Server, path, op, key, field string, keys []string, cases []map[string]any) {
	t.Helper()
	req := map[string]any{}
	if p, ok := cases[0]["params"].(map[string]any); ok {
		maps.Copy(req, p)
	}
	items := []any{}
	for _, c := range cases {
		items = append(items, item(c, keys))
	}
	req[field] = items
	code, _, body := post(t, s.URL+path, req)
	if code != http.StatusOK {
		t.Fatalf("%s: status %d %s", op, code, body)
	}
	var got struct{ Results []map[string]any }
	if err := casejson.Decode(body, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != len(cases) {
		t.Fatalf("%s %s: %d results for %d cases", op, key, len(got.Results), len(cases))
	}
	for i, c := range cases {
		if want := results(c, keys); !casejson.Same(got.Results[i], want) {
			t.Errorf("%s %v %v %v:\n got  %v\n want %v", op, c["note"], item(c, keys), c["params"], got.Results[i], want)
		}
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
	{"country without postal codes", "/postal-codes/lookup", map[string]any{"country": "FR", "values": []string{"75001"}}},
	{"address too long", "/addresses/parse", map[string]any{"country": "ES", "values": []string{strings.Repeat("a", 501)}}},
	{"too many texts", "/contacts/extract", map[string]any{"country": "CN", "values": make([]string, 101)}},
}

func TestGearErrors(t *testing.T) {
	s := serverWith(t, dataDir(t), gearkit.Config{})
	for _, c := range []struct {
		name, path string
		body       any
		code       string
	}{
		{"country without postal code format", "/postal-codes/check", map[string]any{"country": "XX", "values": []string{"1"}}, "address.unknown_country"},
		{"level of another country", "/divisions/lookup", map[string]any{"country": "CN", "level": "municipality", "values": []string{"1"}}, "address.unknown_level"},
		{"level of a list query", "/divisions/list", map[string]any{"country": "ES", "queries": []any{map[string]any{"level": "county"}}}, "address.unknown_level"},
	} {
		code, _, body := post(t, s.URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if code != http.StatusBadRequest || p["code"] != c.code || p["retryable"] != false {
			t.Errorf("%s: %d %s", c.name, code, body)
		}
	}
	empty := serverWith(t, t.TempDir(), gearkit.Config{})
	for path, body := range map[string]any{
		"/divisions/lookup":    map[string]any{"country": "ES", "values": []string{"28"}},
		"/divisions/list":      map[string]any{"country": "CN", "queries": []any{map[string]any{}}},
		"/postal-codes/check":  map[string]any{"country": "ES", "values": []string{"28013"}},
		"/postal-codes/lookup": map[string]any{"country": "ES", "values": []string{"28013"}},
		"/addresses/parse":     map[string]any{"country": "CN", "values": []string{"北京市"}},
		"/contacts/extract":    map[string]any{"country": "CN", "values": []string{"张三 北京市"}},
	} {
		code, _, b := post(t, empty.URL+path, body)
		var p map[string]any
		_ = json.Unmarshal(b, &p)
		if code != http.StatusServiceUnavailable || p["code"] != gearkit.CodeDataMissing {
			t.Errorf("%s without data: %d %s", path, code, b)
		}
	}
	own := t.TempDir()
	if err := datapack.Install(own, Manifest); err != nil {
		t.Fatal(err)
	}
	noPhones := serverWith(t, own, gearkit.Config{})
	code, _, b := post(t, noPhones.URL+"/contacts/extract", map[string]any{"country": "CN", "values": []string{"张三 北京市"}})
	if code != http.StatusOK {
		t.Errorf("text without a phone candidate needs no phone data: %d %s", code, b)
	}
	code, _, b = post(t, noPhones.URL+"/contacts/extract", map[string]any{"country": "CN", "values": []string{"张三 13800138000"}})
	var p map[string]any
	_ = json.Unmarshal(b, &p)
	if code != http.StatusServiceUnavailable || p["code"] != gearkit.CodeDataMissing {
		t.Errorf("phones without identifier's data: %d %s", code, b)
	}
}

func TestRejectedRequests(t *testing.T) {
	server := sync.OnceValue(func() *httptest.Server { return serverWith(t, dataDir(t), gearkit.Config{}) })
	for _, c := range rejected {
		code, ct, body := post(t, server().URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if code != http.StatusBadRequest || ct != "application/problem+json" || p["code"] != gearkit.CodeInvalidRequest || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
}
