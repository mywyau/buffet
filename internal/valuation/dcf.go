package valuation

import (
	"errors"
	"fmt"
	"hypnoshroom.local/research/internal/securities"
	"hypnoshroom.local/research/internal/statements"
	"math"
	"time"
)

type Assumptions struct {
	Years        int     `json:"years"`
	Bear         float64 `json:"bear"`
	Base         float64 `json:"base"`
	Bull         float64 `json:"bull"`
	Margin       float64 `json:"margin"`
	Tax          float64 `json:"tax"`
	Reinvestment float64 `json:"reinvestment"`
	WACC         float64 `json:"wacc"`
	Terminal     float64 `json:"terminal"`
	ExcessCash   float64 `json:"excessCash"`
	Debt         float64 `json:"debt"`
	OtherClaims  float64 `json:"otherClaims"`
	Shares       float64 `json:"shares"`
	Price        float64 `json:"price"`
}
type Year struct {
	Year         int     `json:"year"`
	Revenue      float64 `json:"revenue"`
	EBIT         float64 `json:"ebit"`
	NOPAT        float64 `json:"nopat"`
	Reinvestment float64 `json:"reinvestment"`
	FCFF         float64 `json:"fcff"`
	PV           float64 `json:"pv"`
}
type Scenario struct {
	Name       string   `json:"name"`
	Growth     float64  `json:"growth"`
	Forecast   []Year   `json:"forecast"`
	TerminalPV float64  `json:"terminalPV"`
	EV         float64  `json:"ev"`
	Equity     float64  `json:"equity"`
	PerShare   float64  `json:"perShare"`
	Safety     *float64 `json:"safety"`
	Upside     float64  `json:"upside"`
}
type Cell struct {
	WACC     float64  `json:"wacc"`
	Terminal float64  `json:"terminal"`
	PerShare *float64 `json:"perShare"`
}
type Result struct {
	Model         string          `json:"model"`
	CIK           string          `json:"cik"`
	AsOf          time.Time       `json:"asOf"`
	Input         statements.Fact `json:"input"`
	Assumptions   Assumptions     `json:"assumptions"`
	Scenarios     []Scenario      `json:"scenarios"`
	Sensitivity   []Cell          `json:"sensitivity"`
	ImpliedGrowth *float64        `json:"impliedGrowth"`
	Warnings      []string        `json:"warnings"`
	Applicability string          `json:"applicability"`
	Confidence    string          `json:"confidence"`
	Completeness  string          `json:"completeness"`
}

func between(x, a, b float64) bool { return x >= a && x <= b }
func (a Assumptions) validate() error {
	if a.Years < 1 || a.Years > 20 {
		return errors.New("forecast horizon must be 1–20 years")
	}
	if !between(a.Bear, -0.5, 0.5) || !between(a.Base, a.Bear, 0.5) || !between(a.Bull, a.Base, 0.5) {
		return errors.New("growth rates must be ordered bear ≤ base ≤ bull within ±50%")
	}
	if !between(a.Margin, 0.0001, 1) || !between(a.Tax, 0, 0.99) || !between(a.Reinvestment, 0, 0.99) {
		return errors.New("use a positive normalized margin up to 100%, tax and reinvestment from 0–99%")
	}
	if !between(a.WACC, 0.001, 1) || !between(a.Terminal, -0.1, 0.15) || a.WACC-a.Terminal <= 1e-12 {
		return errors.New("WACC must exceed terminal growth; WACC range 0.1–100%, terminal range −10–15%")
	}
	if !between(a.Shares, 0.000001, 1e18) || !between(a.Price, 0.000001, 1e12) || !between(a.Debt, 0, 1e20) || !between(a.ExcessCash, 0, 1e20) || !between(a.OtherClaims, -1e20, 1e20) {
		return errors.New("enter positive shares and price, nonnegative debt and excess cash, and finite net other claims")
	}
	return nil
}
func scenario(name string, r, g float64, a Assumptions) Scenario {
	s := Scenario{Name: name, Growth: g}
	for i := 1; i <= a.Years; i++ {
		r *= 1 + g
		ebit := r * a.Margin
		n := ebit * (1 - a.Tax)
		investment := n * a.Reinvestment
		fcff := n - investment
		pv := fcff / math.Pow(1+a.WACC, float64(i))
		s.EV += pv
		s.Forecast = append(s.Forecast, Year{i, r, ebit, n, investment, fcff, pv})
	}
	s.TerminalPV = s.Forecast[a.Years-1].PV * (1 + a.Terminal) / (a.WACC - a.Terminal)
	s.EV += s.TerminalPV
	s.Equity = s.EV + a.ExcessCash - a.Debt - a.OtherClaims
	s.PerShare = s.Equity / a.Shares
	if s.PerShare > 0 {
		m := 1 - a.Price/s.PerShare
		s.Safety = &m
	}
	s.Upside = s.PerShare/a.Price - 1
	return s
}
func Calculate(c securities.Company, asOf time.Time, p statements.Period, a Assumptions) (Result, error) {
	var z Result
	if review := c.ModelReview(); review != nil {
		return z, fmt.Errorf("%s requires %s. %s", c.Name, review.Method, review.Reason)
	}
	if !c.Applicable() {
		return z, errors.New("requires a classified single-listed operating company; specialist and multi-class issuers need separate review")
	}
	if err := a.validate(); err != nil {
		return z, err
	}
	f, ok := p.Facts["revenue"]
	if !ok || f.Unit != "USD" || !between(f.Number(), 0.000001, 1e20) || f.Available.After(asOf) || !statements.Annual(f.Start, f.End) {
		return z, errors.New("a positive eligible annual USD revenue observation is required")
	}
	r := f.Number()
	z = Result{Model: "FCFF / 1.0", CIK: c.CIK, AsOf: asOf, Input: f, Assumptions: a, Applicability: "Single-listed operating company, nominal USD", Confidence: "Uncalibrated; conditional on analyst assumptions", Completeness: "Annual revenue and all required analyst assumptions supplied", Warnings: []string{"Filing acceptance is a proxy for public availability. Annual revenue is used as the current run rate.", "Price, shares, net claims, normalized margin and reinvestment are analyst assumptions."}}
	z.Warnings = append(z.Warnings, p.Warnings...)
	cash, hasCash := p.Facts["operating_cash"]
	capex, hasCapex := p.Facts["capex"]
	if hasCash && hasCapex && cash.Number() <= capex.Number() {
		z.Warnings = append(z.Warnings, "Historical operating cash flow less capex was nonpositive. Review the normalized forecast.")
	}
	if end, _ := time.Parse(time.DateOnly, p.End); asOf.Sub(end) > 548*24*time.Hour {
		z.Warnings = append(z.Warnings, "Revenue period ended more than 18 months before valuation.")
	}
	if op, ok := p.Facts["operating_income"]; !ok || op.Number() <= 0 {
		z.Warnings = append(z.Warnings, "Positive forecast profitability requires independent support.")
	}
	for _, item := range []struct {
		name   string
		growth float64
	}{{"Bear", a.Bear}, {"Base", a.Base}, {"Bull", a.Bull}} {
		s := scenario(item.name, r, item.growth, a)
		z.Scenarios = append(z.Scenarios, s)
		if s.Equity <= 0 {
			z.Warnings = append(z.Warnings, fmt.Sprintf("%s residual equity is nonpositive.", s.Name))
		}
	}
	for _, dw := range []float64{-.01, 0, .01} {
		for _, dg := range []float64{-.005, 0, .005} {
			b := a
			b.WACC += dw
			b.Terminal += dg
			cell := Cell{WACC: b.WACC, Terminal: b.Terminal}
			if b.validate() == nil {
				v := scenario("Sensitivity", r, b.Base, b).PerShare
				cell.PerShare = &v
			}
			z.Sensitivity = append(z.Sensitivity, cell)
		}
	}
	// With positive FCFF and fixed margins the price is strictly increasing in growth.
	lo, hi := -0.50, 0.50
	if scenario("", r, lo, a).PerShare <= a.Price && scenario("", r, hi, a).PerShare >= a.Price {
		for i := 0; i < 64; i++ {
			mid := (lo + hi) / 2
			if scenario("", r, mid, a).PerShare < a.Price {
				lo = mid
			} else {
				hi = mid
			}
		}
		v := (lo + hi) / 2
		z.ImpliedGrowth = &v
	} else {
		z.Warnings = append(z.Warnings, "No implied growth solution within −50% to +50%.")
	}
	return z, nil
}
