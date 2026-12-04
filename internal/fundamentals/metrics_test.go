package fundamentals

import (
	"hypnoshroom.local/research/internal/statements"
	"testing"
)

func TestIndependentRatios(t *testing.T) {
	p := statements.Period{Facts: map[string]statements.Fact{}}
	for k, v := range map[string]string{"revenue": "80", "gross_profit": "20", "operating_income": "-10", "net_income": "0", "current_assets": "12", "current_liabilities": "8", "operating_cash": "6", "capex": "9"} {
		p.Facts[k] = statements.Fact{Value: v, Unit: "USD"}
	}
	expect := map[string]float64{"gross_margin": 0.25, "operating_margin": -.125, "net_margin": 0, "current_ratio": 1.5, "free_cash_flow": -3}
	for _, m := range Calculate(p) {
		if m.Value == nil || *m.Value != expect[m.Key] {
			t.Error(m)
		}
	}
	p.Facts["current_liabilities"] = statements.Fact{Unit: "USD", Value: "0"}
	delete(p.Facts, "capex")
	p.Facts["revenue"] = statements.Fact{Unit: "EUR", Value: "80"}
	for _, m := range Calculate(p) {
		if m.Value != nil || m.Reason == "" {
			t.Fatal(m)
		}
	}
}
