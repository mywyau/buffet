package fundamentals

import (
	"hypnoshroom.local/research/internal/statements"
	"math"
)

type Metric struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Formula string   `json:"formula"`
	Inputs  []string `json:"inputs"`
	Format  string   `json:"format"`
	Value   *float64 `json:"value"`
	Reason  string   `json:"reason,omitempty"`
}

func Calculate(p statements.Period) []Metric {
	metrics := []Metric{
		{Key: "gross_margin", Label: "Gross margin", Formula: "Gross profit / revenue", Inputs: []string{"gross_profit", "revenue"}, Format: "percent"},
		{Key: "operating_margin", Label: "Operating margin", Formula: "Operating income / revenue", Inputs: []string{"operating_income", "revenue"}, Format: "percent"},
		{Key: "net_margin", Label: "Net margin", Formula: "Net income / revenue", Inputs: []string{"net_income", "revenue"}, Format: "percent"},
		{Key: "current_ratio", Label: "Current ratio", Formula: "Current assets / current liabilities", Inputs: []string{"current_assets", "current_liabilities"}, Format: "multiple"},
		{Key: "free_cash_flow", Label: "Free cash flow", Formula: "Operating cash flow − purchases of property, plant and equipment", Inputs: []string{"operating_cash", "capex"}, Format: "USD"},
	}
	for i := range metrics {
		m := &metrics[i]
		a, ok := p.Facts[m.Inputs[0]]
		b, bok := p.Facts[m.Inputs[1]]
		if !ok || !bok || a.Unit != "USD" || b.Unit != "USD" {
			m.Reason = "Missing comparable USD input"
			continue
		}
		var n float64
		if m.Key == "free_cash_flow" {
			n = a.Number() - b.Number()
		} else if b.Number() > 0 {
			n = a.Number() / b.Number()
		} else {
			m.Reason = "Denominator must be positive"
			continue
		}
		if math.IsInf(n, 0) || math.IsNaN(n) {
			m.Reason = "Outside calculation range"
			continue
		}
		m.Value = &n
	}
	return metrics
}
