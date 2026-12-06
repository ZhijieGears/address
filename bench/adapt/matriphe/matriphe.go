package matriphe

import (
	"github.com/matriphe/postcode"

	"github.com/ZhijieGears/address/bench/cases"
)

type input struct {
	rule *postcode.Postcode
	code string
}

// Prepare makes the country's rule of matriphe/postcode v0.1.2, which a caller makes once and keeps; nil for a
// country it has no rule for.
func Prepare(c map[string]any) any {
	p, err := postcode.In(cases.Param(c, "country"))
	if err != nil {
		p = nil
	}
	return input{p, cases.Normalized(c)}
}

// Run checks the code with the rule; matriphe/postcode v0.1.2 has no rules per subdivision.
func Run(a any) any {
	in, _ := a.(input)
	switch {
	case in.rule == nil:
		return map[string]any{"status": "no_postal_codes"}
	case in.rule.IsValid(in.code):
		return map[string]any{"status": "valid"}
	}
	return map[string]any{"status": "invalid"}
}
