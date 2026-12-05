package ops

import (
	"slices"
	"strings"
	"unicode"

	"github.com/ZhijieGears/address/gen"
)

func esStreetType(word string) (string, bool) {
	switch strings.TrimSuffix(word, ".") {
	case "calle", "c/", "c", "cl", "cll", "carrer", "c/ de", "rua", "r/", "kalea":
		return "Calle", true
	case "avenida", "av", "avda", "avd", "avinguda", "avgda", "etorbidea":
		return "Avenida", true
	case "plaza", "pl", "pza", "plza", "placa", "praza", "pz":
		return "Plaza", true
	case "paseo", "p", "po", "pº", "ps", "pso", "passeig", "pg":
		return "Paseo", true
	case "carretera", "ctra", "crta", "cr":
		return "Carretera", true
	case "camino", "cmno", "cm", "cami":
		return "Camino", true
	case "ronda", "rda":
		return "Ronda", true
	case "travesia", "trva", "trav", "tr", "travessera", "trv":
		return "Travesía", true
	case "glorieta", "gta", "glta":
		return "Glorieta", true
	case "rambla", "rbla":
		return "Rambla", true
	case "via":
		return "Vía", true
	case "urbanizacion", "urb":
		return "Urbanización", true
	case "callejon", "cjon", "cjn":
		return "Callejón", true
	case "cuesta", "cta":
		return "Cuesta", true
	case "bulevar", "blvr", "bulevard":
		return "Bulevar", true
	case "poligono", "pol", "polig":
		return "Polígono", true
	case "costanilla":
		return "Costanilla", true
	case "pasaje", "psje", "passatge":
		return "Pasaje", true
	}
	return "", false
}

func esProvinceAlias(folded string) string {
	switch folded {
	case "alava":
		return "01"
	case "baleares", "islas baleares":
		return "07"
	case "la coruna", "coruna":
		return "15"
	case "gerona":
		return "17"
	case "guipuzcoa":
		return "20"
	case "lerida":
		return "25"
	case "orense":
		return "32"
	case "vizcaya":
		return "48"
	}
	return ""
}

func (d *Divisions) parseES(value string, day int64) gen.ParsedAddress {
	out := gen.ParsedAddress{Divisions: []gen.Division{}, Problems: []gen.ParseProblem{}}
	text := strings.Join(strings.Fields(halfWidth(value)), " ")
	text = strings.NewReplacer("(", ",", ")", ",", ";", ",").Replace(text)
	var parts []string
	for _, p := range strings.Split(text, ",") {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	lo := max(1, len(parts)-2)
	for i := len(parts) - 1; i >= 0 && !out.PostalCode.Set; i-- {
		words := strings.Fields(parts[i])
		for j := len(words) - 1; j >= 0; j-- {
			if !isDigits(words[j], 5) || i == 0 && j == 0 && len(parts) > 1 {
				continue
			}
			out.PostalCode = gen.NewOptString(words[j])
			var split []string
			if j > 0 {
				split = append(split, strings.Join(words[:j], " "))
			}
			lo = i + len(split)
			if j+1 < len(words) {
				split = append(split, strings.Join(words[j+1:], " "))
			}
			parts = slices.Concat(parts[:i], split, parts[i+1:])
			break
		}
	}
	var municipalities []int
	postalProvince := ""
	if out.PostalCode.Set {
		postalProvince = out.PostalCode.Value[:2]
	}
	type place struct {
		municipalities []int
		province       string
	}
	var places []place
	first := len(parts)
	for i := len(parts) - 1; i >= lo; i-- {
		f := fold(parts[i])
		pl := place{province: d.esProvince(f, day), municipalities: d.named(f, "municipality", day, func(int) bool { return true })}
		if pl.province == "" && len(pl.municipalities) == 0 {
			break
		}
		places = append([]place{pl}, places...)
		first = i
	}
	province := ""
	for _, pl := range places {
		if municipalities == nil && len(pl.municipalities) > 0 {
			municipalities = pl.municipalities
			continue
		}
		if pl.province != "" {
			province = pl.province
		}
	}
	switch {
	case province != "" && postalProvince != "" && province != postalProvince:
		out.Problems = append(out.Problems, ProblemPostalCodeMismatch)
	case province == "":
		province = postalProvince
	}
	parts = parts[:first]
	var lowest []int
	switch {
	case len(municipalities) > 0:
		in := slices.DeleteFunc(slices.Clone(municipalities), func(r int) bool { return province != "" && d.Pack.Value(r, "parent") != province })
		switch {
		case len(in) > 0:
			lowest = in
		case out.PostalCode.Set:
			out.Problems = append(out.Problems, ProblemPostalCodeMismatch)
			lowest = municipalities
		default:
			lowest = municipalities
		}
	case province != "":
		if r, ok := d.at("province", province, day); ok {
			lowest = []int{r}
		}
	}
	d.resolve(lowest, day, &out)
	var rest []string
	if len(parts) > 0 {
		esStreet(parts[0], &out)
		for _, p := range parts[1:] {
			if !out.Number.Set {
				if n, tail, ok := esNumber(p); ok {
					out.Number = gen.NewOptString(n)
					p = tail
				}
			}
			if p = esFloorDoor(p, &out); p != "" {
				rest = append(rest, p)
			}
		}
	}
	if !out.Street.Set {
		out.Problems = append(out.Problems, ProblemNoStreet)
	}
	if len(rest) > 0 {
		out.Detail = gen.NewOptString(strings.Join(rest, ", "))
	}
	return out
}

func isDigits(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (d *Divisions) esProvince(folded string, day int64) string {
	for _, r := range d.names[folded] {
		if d.validOn(int(r), day) && d.Pack.Value(int(r), "level") == "province" {
			return d.Pack.Value(int(r), "code")
		}
	}
	return esProvinceAlias(folded)
}

func esStreet(part string, out *gen.ParsedAddress) {
	words := strings.Fields(part)
	if len(words) == 0 {
		return
	}
	lead := fold(words[0])
	if strings.HasPrefix(strings.ToLower(words[0]), "c/") && len(words[0]) > 2 {
		words = append([]string{"c/", words[0][2:]}, words[1:]...)
		lead = "c/"
	}
	if t, ok := esStreetType(lead); ok && len(words) > 1 {
		out.StreetType = gen.NewOptString(t)
		words = words[1:]
	} else if len(words) > 1 {
		for i := 1; i < len(words); i++ {
			if w := fold(words[i]); w == "kalea" || w == "etorbidea" {
				t, _ := esStreetType(w)
				out.StreetType = gen.NewOptString(t)
				words = slices.Delete(words, i, i+1)
				break
			}
		}
	}
	name := strings.Join(words, " ")
	if n, tail, ok := esNumberInside(name); ok {
		out.Number = gen.NewOptString(n)
		name = strings.TrimSpace(tail[0])
		if t := esFloorDoor(tail[1], out); t != "" {
			out.Detail = gen.NewOptString(t)
		}
	}
	if name != "" {
		out.Street = gen.NewOptString(name)
	}
}

func esNumberInside(s string) (string, [2]string, bool) {
	words := strings.Fields(s)
	for i := 1; i < len(words); i++ {
		w := fold(words[i])
		if w == "n" || w == "no" || w == "nº" || w == "num" || w == "numero" || w == "n°" {
			continue
		}
		if n, tail, ok := esNumber(strings.Join(words[i:], " ")); ok {
			j := i
			for j > 1 && slices.Contains([]string{"n", "no", "nº", "num", "numero", "n°"}, fold(words[j-1])) {
				j--
			}
			return n, [2]string{strings.Join(words[:j], " "), tail}, true
		}
	}
	return "", [2]string{}, false
}

func esNumber(s string) (string, string, bool) {
	s = strings.TrimSpace(s)
	for _, p := range []string{"nº", "n°", "núm.", "num.", "número", "numero", "no."} {
		if t, ok := cutPrefixFold(s, p); ok {
			s = strings.TrimSpace(t)
			break
		}
	}
	if t, ok := cutPrefixFold(s, "s/n"); ok {
		return "s/n", strings.TrimSpace(t), true
	}
	i := digitsAt(s, 0)
	if i == 0 {
		return "", s, false
	}
	if i < len(s) && unicode.IsLetter(rune(s[i])) && (i+1 == len(s) || s[i+1] == ' ') && s[i] != 'o' {
		i++
	}
	for _, joiner := range []string{"-", " - ", " y "} {
		if strings.HasPrefix(s[i:], joiner) {
			if j := digitsAt(s, i+len(joiner)); j > i+len(joiner) {
				i = j
			}
			break
		}
	}
	if t, ok := cutPrefixFold(s[i:], " bis"); ok && (t == "" || t[0] == ' ') {
		i = len(s) - len(t)
	}
	if i < len(s) && s[i] != ' ' {
		return "", s, false
	}
	return s[:i], strings.TrimSpace(s[i:]), true
}

func digitsAt(s string, i int) int {
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i
}

func cutPrefixFold(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return s[len(prefix):], true
	}
	return s, false
}

func esFloorDoor(part string, out *gen.ParsedAddress) string {
	words := strings.Fields(strings.NewReplacer("º", "º ", "ª", "ª ", "°", "° ").Replace(part))
	var rest []string
	for i := 0; i < len(words); i++ {
		w := words[i]
		f := strings.TrimSuffix(fold(w), ".")
		switch {
		case !out.Floor.Set && (f == "piso" || f == "planta" || f == "pl") && i+1 < len(words):
			out.Floor = gen.NewOptString(strings.TrimRight(words[i+1], "ºª°."))
			i++
		case !out.Door.Set && (f == "puerta" || f == "pta" || f == "pt") && i+1 < len(words):
			out.Door = gen.NewOptString(esDoor(words[i+1]))
			i++
		case !out.Floor.Set && esFloorWord(f) != "":
			out.Floor = gen.NewOptString(esFloorWord(f))
		case !out.Floor.Set && strings.ContainsAny(w, "ºª°") && digitsAt(w, 0) > 0 && digitsAt(w, 0) == len(strings.TrimRight(w, "ºª°.")):
			out.Floor = gen.NewOptString(strings.TrimRight(w, "ºª°."))
		case out.Floor.Set && !out.Door.Set && esDoor(strings.Trim(w, "-")) != "":
			out.Door = gen.NewOptString(esDoor(strings.Trim(w, "-")))
		case w == "-":
		default:
			rest = append(rest, w)
		}
	}
	return strings.Join(rest, " ")
}

func esFloorWord(f string) string {
	switch f {
	case "bajo", "bj", "bajos":
		return "bajo"
	case "entresuelo", "entlo", "entl", "entreplanta":
		return "entresuelo"
	case "principal", "pral", "ppal":
		return "principal"
	case "atico", "at":
		return "ático"
	case "sotano":
		return "sótano"
	case "semisotano":
		return "semisótano"
	}
	return ""
}

func esDoor(w string) string {
	f := strings.TrimSuffix(fold(w), ".")
	switch f {
	case "izq", "izda", "izqda", "izquierda", "iz":
		return "izquierda"
	case "dcha", "dch", "der", "dra", "derecha":
		return "derecha"
	case "centro", "ctro", "cto":
		return "centro"
	case "int", "interior":
		return "interior"
	case "ext", "exterior":
		return "exterior"
	}
	if len(f) == 1 && f[0] >= 'a' && f[0] <= 'z' {
		return strings.ToUpper(f)
	}
	if n := digitsAt(f, 0); n > 0 && n == len(f) && n <= 3 {
		return f
	}
	return ""
}
