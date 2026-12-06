package pupukcontacts

import (
	"github.com/pupuk/addr"

	"github.com/ZhijieGears/address/bench/cases"
)

func Prepare(c map[string]any) any { return cases.Value(c) }

func Run(in any) any {
	s, _ := in.(string)
	a := addr.Smart(s)
	return map[string]any{"name": a.Name, "mobile": a.Mobile, "province": a.Province, "city": a.City, "county": a.Region}
}
