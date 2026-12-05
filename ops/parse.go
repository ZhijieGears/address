package ops

import (
	"slices"

	"github.com/ZhijieGears/address/gen"
)

// ogen v1.27.0 generates no constants for an x-extensible-enum.
const (
	ProblemNoDivision         gen.ParseProblem = "no_division"
	ProblemAmbiguousDivision  gen.ParseProblem = "ambiguous_division"
	ProblemPostalCodeMismatch gen.ParseProblem = "postal_code_mismatch"
	ProblemNoStreet           gen.ParseProblem = "no_street"
)

var Problems = []gen.ParseProblem{ProblemNoDivision, ProblemAmbiguousDivision, ProblemPostalCodeMismatch, ProblemNoStreet}

// Parse reads one address of the country (contract/openapi.yaml parseAddresses).
func (d *Divisions) Parse(value string, day int64) gen.ParsedAddress {
	if d.country == "ES" {
		return d.parseES(value, day)
	}
	return d.parseCN(value, day)
}

// depth is the position of a level among the country's levels, from the top.
func (d *Divisions) depth(r int) int {
	return slices.Index(Levels(d.country), d.Pack.Value(r, "level"))
}

// descends tells whether r lies under one of the rows of above on a day (or above is empty).
func (d *Divisions) descends(r int, above []int, day int64) bool {
	if len(above) == 0 {
		return true
	}
	for _, p := range d.chain(r, day) {
		if slices.Contains(above, p) {
			return true
		}
	}
	return false
}

// resolve gives the divisions of an address from the rows its lowest named division may be: the chain of the
// only one, or the part of the chains they share and ambiguous_division.
func (d *Divisions) resolve(rows []int, day int64, out *gen.ParsedAddress) {
	if len(rows) == 0 {
		out.Problems = append(out.Problems, ProblemNoDivision)
		return
	}
	if len(rows) == 1 {
		out.Divisions = d.divisions(append(d.chain(rows[0], day), rows[0]))
		return
	}
	shared := d.chain(rows[0], day)
	for _, r := range rows[1:] {
		c := d.chain(r, day)
		n := 0
		for n < len(shared) && n < len(c) && shared[n] == c[n] {
			n++
		}
		shared = shared[:n]
	}
	out.Divisions = d.divisions(shared)
	out.Problems = append(out.Problems, ProblemAmbiguousDivision)
}

// highest keeps the rows of the highest level among them: a name that is both a province's short form and a
// prefecture's (海南) reads as the province unless what was read before rules it out.
func (d *Divisions) highest(rows []int) []int {
	top := len(Levels(d.country))
	for _, r := range rows {
		top = min(top, d.depth(r))
	}
	return slices.DeleteFunc(rows, func(r int) bool { return d.depth(r) != top })
}

// named gives the divisions of a level ("" for any) in force on a day that a name form names: those holding the
// name on the day, else those that held it before or after under the same code (Palma de Mallorca, the name of
// Palma from 2012 to 2017, reads as Palma), each kept if keep allows it.
func (d *Divisions) named(form, level string, day int64, keep func(int) bool) []int {
	var now, other []int
	for _, x := range d.names[form] {
		r := int(x)
		if level != "" && d.Pack.Value(r, "level") != level {
			continue
		}
		if d.validOn(r, day) {
			if keep(r) {
				now = append(now, r)
			}
			continue
		}
		if c, ok := d.at(d.Pack.Value(r, "level"), d.code(r), day); ok && keep(c) && !slices.Contains(other, c) {
			other = append(other, c)
		}
	}
	if len(now) > 0 {
		return now
	}
	return other
}
