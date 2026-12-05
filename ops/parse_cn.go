package ops

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ZhijieGears/address/gen"
)

// cnPunctuation is what may stand between the parts of an address.
const cnPunctuation = ",，、:：;；-—–|/"

func (d *Divisions) parseCN(value string, day int64) gen.ParsedAddress {
	out := gen.ParsedAddress{Divisions: []gen.Division{}, Problems: []gen.ParseProblem{}}
	text := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, halfWidth(value))
	if code, rest, ok := cnPostalCode(text); ok {
		out.PostalCode = gen.NewOptString(code)
		text = rest
	}
	for _, p := range []string{"中华人民共和国", "中国"} {
		if t, ok := strings.CutPrefix(text, p); ok {
			text = t
			break
		}
	}
	var current []int
	for {
		text = strings.TrimLeft(text, cnPunctuation)
		if t, ok := strings.CutPrefix(text, "市辖区"); ok && len(current) > 0 {
			text = t
			continue
		}
		rows, n := d.cnMatch(text, current, day)
		if n == 0 {
			break
		}
		current, text = rows, text[n:]
	}
	d.resolve(current, day, &out)
	if detail := strings.TrimLeft(text, cnPunctuation); detail != "" {
		out.Detail = gen.NewOptString(detail)
	}
	return out
}

// cnMatch finds the longest division name at the start of text that is in force on the day and lies under one of
// the rows of above, and gives the divisions of that name at the highest level among them and the name's length.
func (d *Divisions) cnMatch(text string, above []int, day int64) ([]int, int) {
	for n := min(len(text), d.maxName); n > 0; n-- {
		if n < len(text) && !utf8.RuneStart(text[n]) {
			continue
		}
		rows := d.named(text[:n], "", day, func(r int) bool { return !slices.Contains(above, r) && d.descends(r, above, day) })
		if len(rows) > 0 {
			return d.highest(rows), n
		}
	}
	return nil, 0
}

// cnPostalCode takes out a six-digit number standing alone (not part of a longer number, not a house or room
// number followed by 号, 室, 栋, 楼, 层, 幢, 弄 or 巷), with a label 邮编 or 邮政编码 before it.
func cnPostalCode(text string) (string, string, bool) {
	isDigit := func(i int) bool { return i >= 0 && i < len(text) && text[i] >= '0' && text[i] <= '9' }
	for i := 0; i+6 <= len(text); i++ {
		if isDigit(i-1) || isDigit(i+6) {
			continue
		}
		all := true
		for j := i; j < i+6; j++ {
			all = all && isDigit(j)
		}
		if !all {
			continue
		}
		after := text[i+6:]
		if r, _ := utf8.DecodeRuneInString(after); strings.ContainsRune("号室栋楼层幢弄巷#-", r) {
			continue
		}
		before := text[:i]
		before = strings.TrimRight(before, ":：")
		for _, label := range []string{"邮政编码", "邮编"} {
			if b, ok := strings.CutSuffix(before, label); ok {
				before = b
				break
			}
		}
		return text[i : i+6], before + after, true
	}
	return "", text, false
}
