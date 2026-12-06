package data

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/address/ops"
)

// libaddressinputCommit pins the version of https://github.com/google/libaddressinput whose address metadata is read.
const libaddressinputCommit = "81eb9628382b07d371d8ea0b11badf7de3857fd5"

// PostalFormatColumns: a row per country (country set, iso empty) with the regular expression of its postal codes
// (zip, empty when it has none), examples (zipex, comma-separated) and what the codes are called (name_type:
// postal, zip, pin, eircode), and a row per first-level subdivision with an ISO 3166-2 code (iso set, country
// empty) whose zip is the regular expression of the prefixes of its codes.
var PostalFormatColumns = []string{"country", "iso", "zip", "zipex", "name_type"}

// postalFormat reads testdata/countryinfo.txt of libaddressinput, the address metadata of every country as
// key=JSON lines (README of https://github.com/google/libaddressinput: the data served at
// https://chromium-i18n.appspot.com/ssl-address). The
// metadata has no history, so the package is a snapshot.
var postalFormat = build.Recipe{
	License:     "Apache-2.0",
	Attribution: "Address metadata of Google libaddressinput (https://github.com/google/libaddressinput), Apache License 2.0",
	Snapshot:    true,
	Sources: func(time.Time) map[string]string {
		return map[string]string{"countryinfo.txt": "https://raw.githubusercontent.com/google/libaddressinput/" + libaddressinputCommit + "/testdata/countryinfo.txt"}
	},
	Build: func(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
		meta := datapack.Meta{Columns: PostalFormatColumns, Keys: map[string][]string{"country": {"country"}, "iso": {"iso"}}}
		b, err := sources.ReadFile("countryinfo.txt")
		if err != nil {
			return meta, nil, err
		}
		var rows []datapack.Row
		sc := bufio.NewScanner(bytes.NewReader(b))
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			key, value, ok := strings.Cut(sc.Text(), "=")
			if !ok || !strings.HasPrefix(key, "data/") || strings.Contains(key, "--") {
				continue
			}
			var d struct {
				Zip      string `json:"zip"`
				Zipex    string `json:"zipex"`
				NameType string `json:"zip_name_type"`
				ISO      string `json:"isoid"`
			}
			if err := json.Unmarshal([]byte(value), &d); err != nil {
				return meta, nil, fmt.Errorf("countryinfo.txt %s: %w", key, err)
			}
			path := strings.Split(strings.TrimPrefix(key, "data/"), "/")
			switch {
			case len(path) == 1 && len(path[0]) == 2:
				nt := d.NameType
				if nt == "" && d.Zip != "" {
					nt = "postal"
				}
				rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{
					"country": path[0], "zip": d.Zip, "zipex": d.Zipex, "name_type": nt,
				}})
			case len(path) == 2 && d.ISO != "" && d.Zip != "":
				rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{
					"iso": path[0] + "-" + d.ISO, "zip": d.Zip,
				}})
			}
		}
		if err := sc.Err(); err != nil {
			return meta, nil, err
		}
		for _, r := range rows {
			if _, err := regexp.Compile(r.Values["zip"]); err != nil {
				return meta, nil, fmt.Errorf("countryinfo.txt %s%s: %w", r.Values["country"], r.Values["iso"], err)
			}
		}
		if len(rows) < 240 {
			return meta, nil, fmt.Errorf("countryinfo.txt: only %d rows read", len(rows))
		}
		return meta, rows, nil
	},
}

// PostcodeColumns: a row per country the package holds (country set) and a row per postal code (code set, as
// ops.PostcodeKey gives it); places is a JSON array of the places a code serves, each [name, admin1 code, admin1
// name, admin2 code, admin2 name, admin3 code, admin3 name, latitude, longitude] as GeoNames gives them
// (https://download.geonames.org/export/zip/readme.txt), in the file's order.
var PostcodeColumns = []string{"country", "code", "places"}

// postcodeCountries are the countries whose postal code files (https://download.geonames.org/export/zip/) the
// Gear releases.
var postcodeCountries = []string{"CN", "ES"}

// postcodes reads the GeoNames postal code files, one per country (https://download.geonames.org/export/zip/, readme.txt:
// tab-separated country, postal code, place name, admin name1, admin code1, admin name2, admin code2, admin name3,
// admin code3, latitude, longitude, accuracy; CC BY 4.0). GeoNames keeps only the current codes, so the package is
// a snapshot. Every country has the same license and the whole table is under 8 MB (CN and ES 2026-12-05: 4.3 MB
// as two packages), so it is one package (launchpad docs/platform/gears.md section 3.3).
var postcodes = build.Recipe{
	License: "CC-BY-4.0", Attribution: "GeoNames (https://www.geonames.org), CC BY 4.0",
	Snapshot: true,
	Sources: func(time.Time) map[string]string {
		out := map[string]string{}
		for _, c := range postcodeCountries {
			out[c+".zip"] = "https://download.geonames.org/export/zip/" + c + ".zip"
		}
		return out
	},
	Build: func(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
		meta := datapack.Meta{Columns: PostcodeColumns, Keys: map[string][]string{"country": {"country"}, "code": {"code"}}}
		var rows []datapack.Row
		for _, cc := range postcodeCountries {
			r, err := geonamesPostcodes(sources, cc)
			if err != nil {
				return meta, nil, err
			}
			rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{"country": cc}})
			rows = append(rows, r...)
		}
		return meta, rows, nil
	},
}

func geonamesPostcodes(sources *os.Root, cc string) ([]datapack.Row, error) {
	b, err := sources.ReadFile(cc + ".zip")
	if err != nil {
		return nil, err
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, err
	}
	f, err := z.Open(cc + ".txt")
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	txt, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	places := map[string][][]string{}
	for n, line := range strings.Split(strings.TrimRight(string(txt), "\n"), "\n") {
		fs := strings.Split(line, "\t")
		if len(fs) != 12 || fs[0] != cc {
			return nil, fmt.Errorf("%s.txt line %d: %q", cc, n+1, line)
		}
		places[fs[1]] = append(places[fs[1]], []string{fs[2], fs[4], fs[3], fs[6], fs[5], fs[8], fs[7], fs[9], fs[10]})
	}
	rows := make([]datapack.Row, 0, len(places))
	for _, code := range slices.Sorted(maps.Keys(places)) {
		j, err := json.Marshal(places[code])
		if err != nil {
			return nil, err
		}
		rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{"code": ops.PostcodeKey(cc, code), "places": string(j)}})
	}
	return rows, nil
}
