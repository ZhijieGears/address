package ops

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ZhijieGears/address/gen"
)

type PhoneCandidate struct {
	start, end int
	Text       string
	Pieces     []PhoneCandidate
}

type Phone struct {
	Valid            bool
	Normalized, Type string
}

type ContactText struct {
	text       string
	Candidates []PhoneCandidate
}

type ContactRules struct {
	phoneRun, cnLabels, esLabels, cnSplit, esSplit *regexp.Regexp
}

func NewContactRules() *ContactRules {
	return &ContactRules{
		phoneRun: regexp.MustCompile(`\+?\d[\d \-.()]{5,22}\d`),
		cnLabels: regexp.MustCompile(`(收货地址|详细地址|所在地区|收货人|收件人|联系人|联系电话|手机号码|手机号|姓名|电话|手机|固话|地址)\s*[:：]?`),
		esLabels: regexp.MustCompile(`(?i)(tel[eé]fono|m[oó]vil|nombre|direcci[oó]n|tel|m[oó]v|dir)\s*[.:]`),
		cnSplit:  regexp.MustCompile(`[\s,，;；、|:：]+`),
		esSplit:  regexp.MustCompile(`\s*(?:[\n,;|]|\s[-–]\s)\s*`),
	}
}

func (r *ContactRules) Text(value string) ContactText {
	t := ContactText{text: halfWidth(value)}
	for _, m := range r.phoneRun.FindAllStringIndex(t.text, -1) {
		c := PhoneCandidate{start: m[0], end: m[1], Text: t.text[m[0]:m[1]]}
		if strings.Contains(c.Text, " ") {
			at := m[0]
			for _, f := range strings.Split(c.Text, " ") {
				if utf8.RuneCountInString(f) >= 7 {
					c.Pieces = append(c.Pieces, PhoneCandidate{start: at, end: at + len(f), Text: f})
				}
				at += len(f) + 1
			}
		}
		t.Candidates = append(t.Candidates, c)
	}
	return t
}

func (t ContactText) Texts() []string {
	var out []string
	for _, c := range t.Candidates {
		out = append(out, c.Text)
		for _, p := range c.Pieces {
			out = append(out, p.Text)
		}
	}
	return out
}

func (d *Divisions) Extract(r *ContactRules, t ContactText, phones []Phone, day int64) gen.ContactResult {
	out := gen.ContactResult{Phones: []gen.ContactPhone{}}
	var b strings.Builder
	at, i := 0, 0
	take := func(c PhoneCandidate, p Phone) {
		b.WriteString(t.text[at:c.start])
		b.WriteString("\n")
		at = c.end
		ph := gen.ContactPhone{Text: c.Text, Normalized: p.Normalized}
		if p.Type != "" {
			ph.Type = gen.NewOptString(p.Type)
		}
		out.Phones = append(out.Phones, ph)
	}
	for _, c := range t.Candidates {
		whole := phones[i]
		pieces := phones[i+1 : i+1+len(c.Pieces)]
		i += 1 + len(c.Pieces)
		if whole.Valid {
			take(c, whole)
			continue
		}
		for k, p := range pieces {
			if p.Valid {
				take(c.Pieces[k], p)
			}
		}
	}
	b.WriteString(t.text[at:])
	rest := b.String()
	var parts []string
	if d.country == "ES" {
		parts = r.esSplit.Split(r.esLabels.ReplaceAllString(rest, "\n"), -1)
	} else {
		parts = r.cnSplit.Split(r.cnLabels.ReplaceAllString(rest, "\n"), -1)
	}
	parts = deleteBlank(parts)
	name := -1
	for k, p := range parts {
		if d.isName(p, day) {
			name = k
			break
		}
	}
	if name >= 0 {
		out.Name = gen.NewOptString(parts[name])
		parts = append(parts[:name:name], parts[name+1:]...)
	}
	if len(parts) == 0 {
		return out
	}
	joined := strings.Join(parts, "")
	if d.country == "ES" {
		joined = strings.Join(parts, ", ")
	}
	out.Address = gen.NewOptString(joined)
	out.Parsed = gen.NewOptParsedAddress(d.Parse(joined, day))
	return out
}

func deleteBlank(parts []string) []string {
	var out []string
	for _, p := range parts {
		if p = strings.Trim(p, " \t-–"); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// cnAddressEnds are the last characters of the generic parts of Chinese place and building names (路, 街, 号 ...),
// written for this Gear from GB/T 2260 names and the forms of street addresses.
const cnAddressEnds = "路街道巷弄号楼室栋幢园区村镇乡县市省州盟旗厦场城院苑庄湾里屯"

var esParticles = map[string]bool{"de": true, "del": true, "la": true, "las": true, "los": true, "y": true, "i": true}

func (d *Divisions) isName(part string, day int64) bool {
	if d.country == "ES" {
		words := strings.Fields(part)
		if len(words) == 0 || len(words) > 5 || !unicode.IsUpper([]rune(words[0])[0]) {
			return false
		}
		if _, ok := esStreetType(fold(words[0])); ok {
			return false
		}
		for _, w := range words {
			first := []rune(w)[0]
			if strings.IndexFunc(w, unicode.IsDigit) >= 0 || !unicode.IsUpper(first) && !esParticles[w] {
				return false
			}
		}
		return !d.namesDivision(part, day)
	}
	n := utf8.RuneCountInString(part)
	if n < 2 || n > 4 {
		return false
	}
	for _, r := range part {
		if !unicode.Is(unicode.Han, r) {
			return false
		}
	}
	last, _ := utf8.DecodeLastRuneInString(part)
	return !strings.ContainsRune(cnAddressEnds, last) && !d.namesDivision(part, day)
}

func (d *Divisions) namesDivision(part string, day int64) bool {
	if d.country == "ES" {
		f := fold(part)
		return esProvinceAlias(f) != "" || len(d.named(f, "", day, func(int) bool { return true })) > 0
	}
	p := d.Parse(part, day)
	return len(p.Divisions) > 0 || slices.Contains(p.Problems, ProblemAmbiguousDivision)
}
