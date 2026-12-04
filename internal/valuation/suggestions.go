package valuation

import (
	"math"
	"slices"
	"time"

	"hypnoshroom.local/research/internal/securities"
	"hypnoshroom.local/research/internal/statements"
)

// Values use API units (fractional rates and whole shares). Sources come from
// the same cutoff as the valuation. Acceptance is an explicit UI action.
type Suggestion struct {
	Field   string            `json:"field"`
	Value   float64           `json:"value"`
	Method  string            `json:"method"`
	Sources []statements.Fact `json:"sources"`
}

func Suggestions(c securities.Company, s statements.Snapshot) []Suggestion {
	out := []Suggestion{}
	ps := s.Periods
	if !c.Applicable() || len(ps) == 0 || (len(ps) > 1 && ps[1].End == ps[0].End) {
		return out
	}
	latest := ps[0]
	for _, rule := range []struct {
		field, numerator, denominator, method string
		low, high                             float64
	}{
		{"margin", "operating_income", "revenue", "Latest annual operating income divided by revenue.", .0001, 1},
		{"tax", "tax_expense", "pretax_income", "Latest annual tax expense divided by pretax income. Check for one-time tax items.", 0, .99},
	} {
		a, aOK := latest.Facts[rule.numerator]
		b, bOK := latest.Facts[rule.denominator]
		if !aOK || !bOK || a.Unit != "USD" || b.Unit != "USD" || b.Number() <= 0 || a.Accession != b.Accession {
			continue
		}
		value := a.Number() / b.Number()
		if between(value, rule.low, rule.high) {
			out = append(out, Suggestion{rule.field, value, rule.method, []statements.Fact{a, b}})
		}
	}
	if f := s.ReportedShares; f != nil && between(f.Number(), 1e-6, 1e18) {
		out = append(out, Suggestion{"shares", f.Number(), "Reported common shares on the cover date. Check later splits, buybacks and dilution.", []statements.Fact{*f}})
	}
	// Stop at the first gap or ambiguous fiscal year; never skip to older history.
	var growth []float64
	var sources []statements.Fact
	for i, p := range ps {
		if i >= 6 || (i+1 < len(ps) && ps[i+1].End == p.End) {
			break
		}
		f, ok := p.Facts["revenue"]
		if !ok || f.Unit != "USD" || !(f.Number() > 0) || !statements.Annual(p.Start, p.End) {
			break
		}
		if i > 0 {
			end, _ := time.Parse(time.DateOnly, p.End)
			if end.AddDate(0, 0, 1).Format(time.DateOnly) != ps[i-1].Start {
				break
			}
			growth = append(growth, sources[i-1].Number()/f.Number()-1)
		}
		sources = append(sources, f)
	}
	if len(growth) < 3 {
		return out
	}
	slices.Sort(growth)
	lo, hi := growth[0], growth[len(growth)-1]
	if !between(lo, -.5, .5) || !between(hi, -.5, .5) {
		return out
	}
	mid := (growth[(len(growth)-1)/2] + growth[len(growth)/2]) / 2
	for _, r := range []struct {
		field, stat string
		value       float64
	}{{"bear", "Lowest", lo}, {"base", "Median", mid}, {"bull", "Highest", hi}} {
		out = append(out, Suggestion{r.field, math.Round(r.value*1e8) / 1e8, r.stat + " annual revenue growth across the displayed consecutive fiscal years. Review its sustainability.", sources})
	}
	return out
}
