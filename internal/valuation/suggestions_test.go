package valuation

import (
	"fmt"
	"math"
	"testing"
	"time"

	"hypnoshroom.local/research/internal/securities"
	"hypnoshroom.local/research/internal/statements"
)

func TestFilingSuggestions(t *testing.T) {
	c := securities.Company{Tickers: []string{"TEST"}, SIC: "3823"}
	var facts []statements.Fact
	for i, v := range []string{"100", "110", "132", "118.8"} {
		y := 2020 + i
		start := fmt.Sprintf("%d-01-01", y)
		end := fmt.Sprintf("%d-12-31", y)
		f := statements.Fact{Metric: "revenue", Start: start, End: end, Unit: "USD", Value: v, Form: "10-K", Accession: fmt.Sprint(y), Available: time.Date(y+1, 2, 1, 0, 0, 0, 0, time.UTC)}
		facts = append(facts, f)
	}
	for k, v := range map[string]string{"operating_income": "23.76", "tax_expense": "3", "pretax_income": "15"} {
		f := facts[3]
		f.Metric = k
		f.Value = v
		facts = append(facts, f)
	}
	share := statements.Fact{Metric: "shares_outstanding", Form: "10-Q", Unit: "shares", End: "2024-04-25", Available: time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC), Value: "500", Accession: "Q1"}
	later := share
	later.Value = "700"
	later.Available = later.Available.AddDate(0, 1, 0)
	later.Accession = "amendment"
	facts = append(facts, share, later)
	snap := statements.Select(facts, share.Available)
	suggestions := Suggestions(c, snap)
	want := map[string]float64{"margin": .2, "tax": .2, "bear": -.1, "base": .1, "bull": .2, "shares": 500}
	if len(suggestions) != len(want) {
		t.Fatal(suggestions)
	}
	for _, s := range suggestions {
		n, ok := want[s.Field]
		if !ok || math.Abs(s.Value-n) > 1e-9 || len(s.Sources) == 0 {
			t.Fatal(s)
		}
		for _, src := range s.Sources {
			if src.Available.After(share.Available) {
				t.Fatal("future source")
			}
		}
	}
	if s := statements.Select(facts, later.Available); s.ReportedShares == nil || s.ReportedShares.Value != "700" {
		t.Fatal("amendment missing")
	}
	earlier := statements.Select(facts, share.Available.Add(-1))
	if earlier.ReportedShares != nil {
		t.Fatal("lookahead")
	}
	conflict := share
	conflict.Value = "600"
	if s := statements.Select(append(facts, conflict), share.Available); s.ReportedShares != nil {
		t.Fatal("ambiguous shares")
	}
	delete(snap.Periods[1].Facts, "revenue")
	delete(snap.Periods[0].Facts, "tax_expense")
	for _, s := range Suggestions(c, snap) {
		if s.Field != "margin" && s.Field != "shares" {
			t.Fatalf("missing data used: %+v", s)
		}
	}
	c.SIC = "6022"
	if len(Suggestions(c, snap)) != 0 {
		t.Fatal("inapplicable issuer")
	}
}
