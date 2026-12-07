package data

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

// DivisionColumns: a row per period of an administrative division. code is the national code, except for a level
// whose codes overlap another level's (ES autonomous communities), whose code is in ccaa instead, so that every
// index holds one division per code at a time; iso the ISO 3166-2 code; parent and parent_level name the division
// above (its national code and level); successors the national codes of the divisions that took over a withdrawn
// one, space-separated.
var DivisionColumns = []string{"code", "ccaa", "iso", "level", "name", "parent", "parent_level", "successors"}

var divisionKeys = map[string][]string{"national": {"code"}, "ccaa": {"ccaa"}, "iso": {"iso"}}

const (
	// areacodesURL is the table of https://github.com/yescallop/areacodes (CC0 1.0): every code above township
	// level from 1981 on, one record per code and name with the years it was in use, and the codes that took over
	// a withdrawn one. Its README: each year's data is the state on 31 December; the next year is added in January.
	areacodesURL = "https://raw.githubusercontent.com/yescallop/areacodes/master/result.csv"
	// areacodesLatestYear is the latest year areacodes covers (https://github.com/yescallop/areacodes README: 1981
	// to 2025).
	areacodesLatestYear = 2025
	ineURL              = "https://www.ine.es/daco/daco42/codmun/"
	// ineLatestList is the year of the latest of INE's yearly lists of municipalities (state on 1 January;
	// https://www.ine.es/daco/daco42/codmun/codmunmapa.htm).
	ineLatestList = 2026
)

func divisionSources(time.Time) map[string]string {
	out := map[string]string{"areacodes-result.csv": areacodesURL}
	out[fmt.Sprintf("ine-diccionario%02d.xlsx", ineLatestList%100)] = fmt.Sprintf("%sdiccionario%02d.xlsx", ineURL, ineLatestList%100)
	out["ine-ccaa-provincia.htm"] = ineURL + "cod_ccaa_provincia.htm"
	for y := 2001; y <= ineLatestList; y++ {
		out[fmt.Sprintf("ine-mod-%d.htm", y)] = fmt.Sprintf("%scodmun%02d/%02dcodmunmod.htm", ineURL, y%100, y%100)
	}
	return out
}

// divisions is split by country (launchpad docs/platform/gears.md section 3.3), as the licences differ: China's
// codes come from yescallop/areacodes under CC0 1.0 (its LICENSE), Spain's from INE, whose statistics are
// published under CC BY 4.0 (INE, Aviso legal, https://www.ine.es/aviso_legal). Both sources publish a new year
// once a year (P1Y): areacodes the state on 31 December in January, INE the state on 1 January early in the year;
// each package covers up to the day its latest year describes.
var divisions = build.Recipe{
	Sources: divisionSources,
	Units:   []string{datapack.CountryUnit + "CN", datapack.CountryUnit + "ES"},
	Unit: func(unit string) build.Package {
		meta := datapack.Meta{Columns: DivisionColumns, Keys: divisionKeys}
		var files []string
		for f := range divisionSources(time.Time{}) {
			if strings.HasPrefix(f, "areacodes-") == (unit == datapack.CountryUnit+"CN") {
				files = append(files, f)
			}
		}
		slices.Sort(files)
		if unit == datapack.CountryUnit+"CN" {
			return build.Package{License: "CC0-1.0", Updates: "P1Y", Files: files, Build: func(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
				meta.Covers = fmt.Sprintf("%d-12-31", areacodesLatestYear)
				rows, err := cnDivisions(sources)
				return meta, rows, err
			}}
		}
		return build.Package{
			License: "CC-BY-4.0", Updates: "P1Y", Files: files,
			Attribution: "Fuente: Instituto Nacional de Estadística (INE), Relación de municipios, provincias, comunidades autónomas y sus códigos (https://www.ine.es), CC BY 4.0",
			Build: func(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
				meta.Covers = fmt.Sprintf("%d-01-01", ineLatestList)
				rows, err := esDivisions(sources)
				return meta, rows, err
			},
		}
	},
}

func yearStart(y int) int64 { return datapack.Day(time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC)) }

// cnISO gives the ISO 3166-2 codes of China's provinces by the first two digits of their division code (ISO
// 3166-2:CN as changed by ISO 3166-2 Newsletter II-3 (2017-11-23), Wikipedia "ISO 3166-2:CN").
func cnISO(code string) string {
	switch code[:2] {
	case "11":
		return "CN-BJ"
	case "12":
		return "CN-TJ"
	case "13":
		return "CN-HE"
	case "14":
		return "CN-SX"
	case "15":
		return "CN-NM"
	case "21":
		return "CN-LN"
	case "22":
		return "CN-JL"
	case "23":
		return "CN-HL"
	case "31":
		return "CN-SH"
	case "32":
		return "CN-JS"
	case "33":
		return "CN-ZJ"
	case "34":
		return "CN-AH"
	case "35":
		return "CN-FJ"
	case "36":
		return "CN-JX"
	case "37":
		return "CN-SD"
	case "41":
		return "CN-HA"
	case "42":
		return "CN-HB"
	case "43":
		return "CN-HN"
	case "44":
		return "CN-GD"
	case "45":
		return "CN-GX"
	case "46":
		return "CN-HI"
	case "50":
		return "CN-CQ"
	case "51":
		return "CN-SC"
	case "52":
		return "CN-GZ"
	case "53":
		return "CN-YN"
	case "54":
		return "CN-XZ"
	case "61":
		return "CN-SN"
	case "62":
		return "CN-GS"
	case "63":
		return "CN-QH"
	case "64":
		return "CN-NX"
	case "65":
		return "CN-XJ"
	case "71":
		return "CN-TW"
	case "81":
		return "CN-HK"
	case "82":
		return "CN-MO"
	}
	return ""
}

type cnEntry struct{ name, parent, parentLevel string }

// cnDivisions reads the yearly lists out of areacodes' table: a record's code and name are in the list of every
// year from its start (启用时间) up to, not including, its end (变更/弃用时间), and the lists give the codes on
// 31 December of their year. A code new in a list, renamed or moved under another division counts from the first
// day of that year (gearkit's rule for dates known to the year), and one missing from a list ends on the first day
// of that year. Codes in the first list (1981) start before the history. The level follows GB/T 2260: xx0000
// province, xxxx00 prefecture, else county; a county's parent is its prefecture when the list has one, else its
// province (municipalities directly under the central government and counties directly under a province). A
// withdrawn record's successors are its new codes (新代码) without a year of their own: a code followed by [year]
// took over part of the area while the record was still in use (areacodes' README).
func cnDivisions(sources *os.Root) ([]datapack.Row, error) {
	recs, err := areacodesRecords(sources)
	if err != nil {
		return nil, err
	}
	const first = 1981
	years := make([]int, 0, areacodesLatestYear-first+1)
	for y := first; y <= areacodesLatestYear; y++ {
		years = append(years, y)
	}
	successors := map[string]map[int]string{}
	lists := make([]map[string]cnEntry, len(years))
	for i, y := range years {
		names := map[string]string{}
		for _, r := range recs {
			if r.start <= y && (r.end == 0 || y < r.end) {
				if _, dup := names[r.code]; dup {
					return nil, fmt.Errorf("areacodes-result.csv: %s in use twice in %d", r.code, y)
				}
				names[r.code] = r.name
			}
		}
		if len(names) < 2500 {
			return nil, fmt.Errorf("areacodes-result.csv: only %d codes in use in %d", len(names), y)
		}
		list := map[string]cnEntry{}
		for c, n := range names {
			e := cnEntry{name: n}
			switch cnLevel(c) {
			case "prefecture":
				e.parent, e.parentLevel = c[:2]+"0000", "province"
			case "county":
				if _, ok := names[c[:4]+"00"]; ok {
					e.parent, e.parentLevel = c[:4]+"00", "prefecture"
				} else {
					e.parent, e.parentLevel = c[:2]+"0000", "province"
				}
			}
			if e.parent != "" {
				if _, ok := names[e.parent]; !ok {
					return nil, fmt.Errorf("areacodes-result.csv: %s has no parent %s in %d", c, e.parent, y)
				}
			}
			list[c] = e
		}
		lists[i] = list
	}
	for _, r := range recs {
		if r.withdrawn {
			if successors[r.code] == nil {
				successors[r.code] = map[int]string{}
			}
			successors[r.code][r.end] = strings.Join(r.successors, " ")
		}
	}
	all := map[string]bool{}
	for _, l := range lists {
		for c := range l {
			all[c] = true
		}
	}
	var rows []datapack.Row
	for _, c := range slices.Sorted(maps.Keys(all)) {
		var cur *datapack.Row
		var curEntry cnEntry
		for i, y := range years {
			e, ok := lists[i][c]
			switch {
			case cur != nil && (!ok || e != curEntry):
				cur.To = yearStart(y)
				if s := successors[c][y]; !ok && s != "" {
					cur.Values["successors"] = s
				}
				rows = append(rows, *cur)
				cur = nil
			}
			if ok && cur == nil {
				from := yearStart(y)
				if i == 0 {
					from = datapack.OpenFrom
				}
				cur = &datapack.Row{From: from, To: datapack.OpenTo, Values: map[string]string{
					"code": c, "level": cnLevel(c), "name": e.name, "parent": e.parent, "parent_level": e.parentLevel,
				}}
				if cnLevel(c) == "province" {
					cur.Values["iso"] = cnISO(c)
				}
				curEntry = e
			}
		}
		if cur != nil {
			rows = append(rows, *cur)
		}
	}
	return rows, nil
}

type areacodesRecord struct {
	code, name string
	start, end int
	withdrawn  bool
	successors []string
}

var areacodesLevel = map[string]string{"省级": "province", "地级": "prefecture", "县级": "county"}

// areacodesRecords reads areacodes' table (https://github.com/yescallop/areacodes README, CSV 汇总表说明): 代码,
// 一级行政区, 二级行政区, 名称, 级别, 状态 (在用 in use, 变更 renamed, 弃用 withdrawn), 启用时间, 变更/弃用时间
// (empty while in use), 新代码 (codes separated by ;, each with an optional [year]).
func areacodesRecords(sources *os.Root) ([]areacodesRecord, error) {
	b, err := sources.ReadFile("areacodes-result.csv")
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(b, []byte("\uFEFF"))))
	all, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("areacodes-result.csv: %w", err)
	}
	header := []string{"代码", "一级行政区", "二级行政区", "名称", "级别", "状态", "启用时间", "变更/弃用时间", "新代码"}
	if len(all) == 0 || !slices.Equal(all[0], header) {
		return nil, fmt.Errorf("areacodes-result.csv: header is not %v", header)
	}
	code := regexp.MustCompile(`^\d{6}$`)
	successor := regexp.MustCompile(`^(\d{6})(?:\[(\d{4})\])?$`)
	var out []areacodesRecord
	for _, f := range all[1:] {
		rec := areacodesRecord{code: f[0], name: f[3], withdrawn: f[5] == "弃用"}
		bad := func(why string) error { return fmt.Errorf("areacodes-result.csv: record %v: %s", f, why) }
		if !code.MatchString(rec.code) || areacodesLevel[f[4]] != cnLevel(rec.code) {
			return nil, bad("code and level disagree with GB/T 2260")
		}
		if rec.start, err = strconv.Atoi(f[6]); err != nil {
			return nil, bad("start year")
		}
		if f[7] != "" {
			if rec.end, err = strconv.Atoi(f[7]); err != nil || rec.end <= rec.start {
				return nil, bad("end year")
			}
		}
		if (f[5] == "在用") != (rec.end == 0) || f[5] != "在用" && f[5] != "变更" && f[5] != "弃用" {
			return nil, bad("status")
		}
		if max(rec.start, rec.end) > areacodesLatestYear {
			return nil, bad(fmt.Sprintf("a year after %d: raise areacodesLatestYear", areacodesLatestYear))
		}
		if rec.withdrawn && f[8] != "" {
			for _, n := range strings.Split(f[8], ";") {
				m := successor.FindStringSubmatch(n)
				if m == nil {
					return nil, bad("new code " + n)
				}
				if m[2] == "" || m[2] == f[7] {
					rec.successors = append(rec.successors, m[1])
				}
			}
		}
		out = append(out, rec)
	}
	return out, nil
}

func cnLevel(code string) string {
	switch {
	case code[2:] == "0000":
		return "province"
	case code[4:] == "00":
		return "prefecture"
	}
	return "county"
}

// esCCAAISO and esProvinceISO give the ISO 3166-2 codes of Spain's autonomous communities and provinces by INE
// code (ISO 3166-2:ES, Wikipedia "ISO 3166-2:ES"); Ceuta and Melilla are autonomous cities in ISO 3166-2, listed
// at the level of the communities, so their INE provinces 51 and 52 have no code of their own.
var esCCAAISO = [...]string{"", "AN", "AR", "AS", "IB", "CN", "CB", "CL", "CM", "CT", "VC", "EX", "GA", "MD", "MC", "NC", "PV", "RI", "CE", "ML"}

var esProvinceISO = [...]string{
	"", "VI", "AB", "A", "AL", "AV", "BA", "PM", "B", "BU", "CC", "CA", "CS", "CR", "CO", "C",
	"CU", "GI", "GR", "GU", "SS", "H", "HU", "J", "LE", "L", "LO", "LU", "M", "MA", "MU", "NA", "OR", "O", "P", "GC",
	"PO", "SA", "TF", "S", "SG", "SE", "SO", "T", "TE", "TO", "V", "VA", "BI", "ZA", "Z", "", "",
}

type esChange struct {
	day                 int64
	kind                string
	code, name, oldName string
	into                string
}

// esDivisions builds Spain's rows: autonomous communities and provinces from INE's table of their codes (no
// changes since 2001; https://www.ine.es/daco/daco42/codmun/cod_ccaa_provincia.htm), municipalities from INE's latest list and, going back, its yearly lists of changes. The
// changes listed on INE's page for year Y happened between 1 January Y-1 and 1 January Y; a change counts from its
// date of effect, else its date of resolution, else (the lists before 2012 give none) 1 January Y-1, gearkit's
// rule for dates known to the year. Corrections of a name's spelling are not changes: the corrected name holds
// throughout.
func esDivisions(sources *os.Root) ([]datapack.Row, error) {
	b, err := sources.ReadFile("ine-ccaa-provincia.htm")
	if err != nil {
		return nil, err
	}
	var rows []datapack.Row
	ccaa := map[string]bool{}
	provinces := map[string]bool{}
	for _, cells := range tableRows(b) {
		if len(cells) != 4 || len(cells[0]) != 2 || len(cells[2]) != 2 || cells[0] == "CODAUTO" {
			continue
		}
		ca, err1 := strconv.Atoi(cells[0])
		pr, err2 := strconv.Atoi(cells[2])
		if err1 != nil || err2 != nil || ca < 1 || ca >= len(esCCAAISO) || pr < 1 || pr >= len(esProvinceISO) {
			return nil, fmt.Errorf("ine-ccaa-provincia.htm: row %v", cells)
		}
		if !ccaa[cells[0]] {
			ccaa[cells[0]] = true
			rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{
				"ccaa": cells[0], "iso": "ES-" + esCCAAISO[ca], "level": "autonomous_community", "name": cells[1],
			}})
		}
		provinces[cells[2]] = true
		v := map[string]string{"code": cells[2], "level": "province", "name": cells[3], "parent": cells[0], "parent_level": "autonomous_community"}
		if esProvinceISO[pr] != "" {
			v["iso"] = "ES-" + esProvinceISO[pr]
		}
		rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: v})
	}
	if len(ccaa) != 19 || len(provinces) != 52 {
		return nil, fmt.Errorf("ine-ccaa-provincia.htm: %d communities and %d provinces", len(ccaa), len(provinces))
	}
	current, err := esCurrent(sources, provinces)
	if err != nil {
		return nil, err
	}
	var changes []esChange
	for y := 2001; y <= ineLatestList; y++ {
		b, err := sources.ReadFile(fmt.Sprintf("ine-mod-%d.htm", y))
		if err != nil {
			return nil, err
		}
		cs, err := esChanges(b, y)
		if err != nil {
			return nil, fmt.Errorf("ine-mod-%d.htm: %w", y, err)
		}
		changes = append(changes, cs...)
	}
	slices.SortStableFunc(changes, func(a, b esChange) int { return int(a.day - b.day) })
	byCode := map[string][]esChange{}
	for _, c := range changes {
		byCode[c.code] = append(byCode[c.code], c)
	}
	codes := slices.Collect(maps.Keys(current))
	for c := range byCode {
		if _, ok := current[c]; !ok {
			codes = append(codes, c)
		}
	}
	slices.Sort(codes)
	for _, c := range codes {
		if !provinces[c[:2]] {
			return nil, fmt.Errorf("municipality %s: no province %s", c, c[:2])
		}
		r, err := esMunicipality(c, current[c], byCode[c])
		if err != nil {
			return nil, err
		}
		rows = append(rows, r...)
	}
	return rows, nil
}

func esCurrent(sources *os.Root, provinces map[string]bool) (map[string]string, error) {
	file := fmt.Sprintf("ine-diccionario%02d.xlsx", ineLatestList%100)
	b, err := sources.ReadFile(file)
	if err != nil {
		return nil, err
	}
	xrows, err := xlsxRows(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	digits := regexp.MustCompile(`^\d+$`)
	out := map[string]string{}
	for _, r := range xrows {
		pro, mun, name := r["B"], r["C"], r["E"]
		if !digits.MatchString(pro) || !digits.MatchString(mun) || name == "" {
			continue
		}
		code := fmt.Sprintf("%02s%03s", pro, mun)
		if len(code) != 5 || !provinces[code[:2]] {
			return nil, fmt.Errorf("%s: row %v", file, r)
		}
		out[code] = name
	}
	if len(out) < 8000 {
		return nil, fmt.Errorf("%s: only %d municipalities read", file, len(out))
	}
	return out, nil
}

// esChanges reads one of INE's yearly pages of changes (https://www.ine.es/daco/daco42/codmun/codmunmapa.htm,
// 2001 to 2026). Its layout changed over the years: codes are written as
// province, municipality and INE's control digit in one cell or several, with or without spaces; the municipality
// a new one was split from, or an extinguished one merged into, is one cell with its code and name or two cells;
// dates are dd/mm/yyyy, dd-mm-yyyy or dd-mm-yy, and missing before 2012.
func esChanges(page []byte, year int) ([]esChange, error) {
	dateRe := regexp.MustCompile(`^(\d{2})[/-](\d{2})[/-](\d{2}|\d{4})$`)
	codeRe := regexp.MustCompile(`^[\d ]+$`)
	leadingCode := regexp.MustCompile(`^(\d[\d ]*\d)\b`)
	parseDate := func(s string) (int64, bool) {
		m := dateRe.FindStringSubmatch(s)
		if m == nil {
			return 0, false
		}
		y, _ := strconv.Atoi(m[3])
		if len(m[3]) == 2 {
			y += 2000
		}
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[1])
		t := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC)
		if t.Day() != d || t.Month() != time.Month(mo) {
			return 0, false
		}
		return datapack.Day(t), true
	}
	fallback := yearStart(year - 1)
	var out []esChange
	section := ""
	for _, cells := range tableRows(page) {
		var nonEmpty []string
		for _, c := range cells {
			if c != "" {
				nonEmpty = append(nonEmpty, c)
			}
		}
		if len(nonEmpty) == 1 && len(cells) <= 2 {
			switch t := nonEmpty[0]; {
			case strings.Contains(t, "creados"):
				section = "created"
			case strings.Contains(t, "desaparecidos"):
				section = "extinguished"
			case strings.HasPrefix(t, "Cambio de denominaci"):
				section = "renamed"
			case strings.HasPrefix(t, "Correcci"):
				section = "corrected"
			}
			continue
		}
		if len(cells) < 3 || cells[0] == "" || cells[0] == "_" || cells[0] == "Provincia" || section == "" || section == "corrected" {
			continue
		}
		// Dates: the last one is the date of effect where the page has both (https://www.ine.es/daco/daco42/codmun/codmunmapa.htm).
		day, dated := int64(0), false
		var rest []string
		for _, c := range cells[1:] {
			if d, ok := parseDate(c); ok {
				day, dated = d, true
			} else if c != "" {
				rest = append(rest, c)
			}
		}
		if !dated {
			day = fallback
		}
		takeCode := func(i int) (string, int, error) {
			digits := ""
			for ; i < len(rest) && codeRe.MatchString(rest[i]) && len(digits) < 6; i++ {
				digits += strings.ReplaceAll(rest[i], " ", "")
			}
			if len(digits) != 6 {
				return "", 0, fmt.Errorf("row %v: no code", cells)
			}
			return digits[:5], i, nil
		}
		switch section {
		case "renamed":
			if len(rest) < 3 {
				return nil, fmt.Errorf("row %v", cells)
			}
			code, i, err := takeCode(1)
			if err != nil {
				return nil, err
			}
			if i >= len(rest) {
				return nil, fmt.Errorf("row %v: no former name", cells)
			}
			out = append(out, esChange{day: day, kind: "renamed", code: code, name: rest[0], oldName: rest[i]})
		case "created", "extinguished":
			code, i, err := takeCode(0)
			if err != nil {
				return nil, err
			}
			if i >= len(rest) {
				return nil, fmt.Errorf("row %v: no name", cells)
			}
			c := esChange{day: day, kind: section, code: code, name: rest[i]}
			if section == "extinguished" && i+1 < len(rest) {
				if m := leadingCode.FindString(rest[i+1]); m != "" {
					if d := strings.ReplaceAll(m, " ", ""); len(d) == 6 {
						c.into = d[:5]
					}
				}
				if c.into == "" {
					return nil, fmt.Errorf("row %v: no code of the municipality it was merged into", cells)
				}
			}
			out = append(out, c)
		}
	}
	return out, nil
}

func esMunicipality(code, current string, changes []esChange) ([]datapack.Row, error) {
	var from, to int64 = datapack.OpenFrom, datapack.OpenTo
	name := current
	successors := ""
	var renames []esChange
	for _, c := range changes {
		switch c.kind {
		case "created":
			from = c.day
		case "extinguished":
			if current != "" {
				return nil, fmt.Errorf("municipality %s %s is extinguished in INE's changes but in the latest list", code, current)
			}
			to, name, successors = c.day, c.name, c.into
		case "renamed":
			renames = append(renames, c)
		}
	}
	if name == "" {
		return nil, fmt.Errorf("municipality %s is neither in the latest list nor extinguished", code)
	}
	values := func(n string) map[string]string {
		return map[string]string{"code": code, "level": "municipality", "name": n, "parent": code[:2], "parent_level": "province"}
	}
	var rows []datapack.Row
	end := to
	for i := len(renames) - 1; i >= 0; i-- {
		r := renames[i]
		if r.day <= from || r.day >= end {
			continue
		}
		rows = append(rows, datapack.Row{From: r.day, To: end, Values: values(name)})
		end, name = r.day, r.oldName
	}
	rows = append(rows, datapack.Row{From: from, To: end, Values: values(name)})
	if successors != "" {
		rows[0].Values["successors"] = successors
	}
	slices.SortFunc(rows, func(a, b datapack.Row) int { return int(a.From - b.From) })
	return rows, nil
}
