package ops

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// nameForms gives the forms of a division's name an address may use, as the parser compares them: CN the full
// name and its short form, ES the folded name and its variants.
func nameForms(country, level, name string) []string {
	switch country {
	case "CN":
		out := []string{name}
		if s := cnShort(level, name); s != name && utf8.RuneCountInString(s) >= 2 {
			out = append(out, s)
		}
		return out
	case "ES":
		var out []string
		for _, v := range esVariants(name) {
			out = append(out, fold(v))
		}
		return out
	}
	return nil
}

// cnEthnicGroups are the 56 ethnic groups of China (GB/T 3304-1991 《中国各民族名称的罗马字母拼写法和代码》),
// longest first so that 维吾尔 is tried before shorter names it ends with.
var cnEthnicGroups = [...]string{
	"柯尔克孜", "乌孜别克", "维吾尔", "哈萨克", "俄罗斯", "鄂温克", "达斡尔", "塔吉克", "塔塔尔", "鄂伦春",
	"蒙古", "布依", "朝鲜", "土家", "哈尼", "傈僳", "高山", "拉祜", "东乡", "纳西", "景颇", "仫佬", "布朗",
	"撒拉", "毛南", "仡佬", "锡伯", "阿昌", "普米", "德昂", "保安", "裕固", "独龙", "赫哲", "门巴", "珞巴",
	"基诺", "汉", "回", "藏", "苗", "彝", "壮", "满", "侗", "瑶", "白", "傣", "黎", "佤", "畲", "水", "土",
	"羌", "怒", "京",
}

// cnShort gives the short form of a division name: without its generic part (省, 市, 自治区, 特别行政区, 地区, 盟,
// 自治州, 县, 区, 旗, 自治县, 自治旗) and the ethnic groups an autonomous division is named after (红河哈尼族彝族
// 自治州 → 红河, 巴音郭楞蒙古自治州 → 巴音郭楞), the forms GB/T 2260 names are commonly shortened to.
func cnShort(level, name string) string {
	s := name
	autonomous := false
	for _, suffix := range []string{"特别行政区", "自治区", "自治州", "自治县", "自治旗"} {
		if t, ok := strings.CutSuffix(s, suffix); ok {
			s, autonomous = t, true
			break
		}
	}
	if autonomous {
		for changed := true; changed; {
			changed = false
			for _, g := range cnEthnicGroups {
				if t, ok := strings.CutSuffix(s, g+"族"); ok && utf8.RuneCountInString(t) >= 2 {
					s, changed = t, true
					break
				}
				if t, ok := strings.CutSuffix(s, g); ok && utf8.RuneCountInString(t) >= 2 {
					s, changed = t, true
					break
				}
			}
		}
		return s
	}
	var suffixes []string
	switch level {
	case "province":
		suffixes = []string{"省", "市"}
	case "prefecture":
		suffixes = []string{"地区", "市", "盟"}
	default:
		suffixes = []string{"县", "区", "市", "旗"}
	}
	for _, suffix := range suffixes {
		if t, ok := strings.CutSuffix(s, suffix); ok {
			return t
		}
	}
	return s
}

// esVariants gives the ways an INE name is written: INE puts the article after the name ("Coruña, A", "Rozas de
// Madrid, Las") and joins the names in two languages with a slash ("Alicante/Alacant", "Donostia/San Sebastián"),
// older lists the article in parentheses ("Laracha (A)").
func esVariants(name string) []string {
	var out []string
	for _, part := range append([]string{name}, strings.Split(name, "/")...) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		out = append(out, part)
		if base, art, ok := strings.Cut(part, ", "); ok && !strings.Contains(art, " ") {
			out = append(out, art+sep(art)+base)
		}
		if base, ok := strings.CutSuffix(part, ")"); ok {
			if b, art, ok := strings.Cut(base, " ("); ok && !strings.Contains(art, " ") {
				out = append(out, art+sep(art)+b, b+", "+art)
			}
		}
	}
	return out
}

// sep joins an article to the name it precedes: elided articles (L', l') without a space.
func sep(article string) string {
	if strings.HasSuffix(article, "'") {
		return ""
	}
	return " "
}

// fold lower-cases and drops the accents and diacritics of Latin letters (ñ to n, ç to c, the middle dot of l·l)
// and makes runs of spaces, hyphens and apostrophes one space, so names compare as people type them.
func fold(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		r = unicode.ToLower(r)
		switch r {
		case 'á', 'à', 'â', 'ä', 'ã':
			r = 'a'
		case 'é', 'è', 'ê', 'ë':
			r = 'e'
		case 'í', 'ì', 'î', 'ï':
			r = 'i'
		case 'ó', 'ò', 'ô', 'ö', 'õ':
			r = 'o'
		case 'ú', 'ù', 'û', 'ü':
			r = 'u'
		case 'ñ':
			r = 'n'
		case 'ç':
			r = 'c'
		case '·', '.':
			continue
		case ' ', '-', '\'', '’', '\t':
			if b.Len() > 0 {
				space = true
			}
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

// halfWidth reads full-width forms (U+FF01 to U+FF5E) as their ASCII characters and the ideographic space as a
// space (Unicode, Halfwidth and Fullwidth Forms block).
func halfWidth(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 0xFF01 && r <= 0xFF5E:
			return r - 0xFEE0
		case r == 0x3000:
			return ' '
		}
		return r
	}, s)
}
