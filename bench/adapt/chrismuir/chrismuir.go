package chrismuir

import (
	apc "github.com/ChrisMuir/address-parse-china"

	"github.com/ZhijieGears/address/bench/cases"
)

func Prepare(c map[string]any) any { return []string{cases.Value(c)} }

func Run(in any) any {
	s, _ := in.([]string)
	l := apc.GeoLocate(s)[0]
	return map[string]any{"province": l.Province, "city": l.City, "county": l.County}
}
