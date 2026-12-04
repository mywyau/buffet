package valuation

import (
	"hypnoshroom.local/research/internal/securities"
	"hypnoshroom.local/research/internal/statements"
	"math"
	"testing"
	"time"
)

func example() (securities.Company, statements.Period, Assumptions) {
	c := securities.Company{SIC: "3823", Tickers: []string{"EX"}}
	f := statements.Fact{Unit: "USD", Value: "1000", Start: "2024-01-01", End: "2024-12-31"}
	p := statements.Period{Start: f.Start, End: f.End, Facts: map[string]statements.Fact{"revenue": f}}
	return c, p, Assumptions{Years: 2, Bear: -.05, Base: 0, Bull: .05, Margin: .2, Tax: .25, Reinvestment: .2, WACC: .1, Terminal: 0, ExcessCash: 40, Debt: 100, OtherClaims: 10, Shares: 10, Price: 113}
}
func approx(t *testing.T, a, b float64) {
	t.Helper()
	if math.Abs(a-b) > 1e-8 {
		t.Fatalf("%g != %g", a, b)
	}
}
func TestFlatPerpetuityAndReverse(t *testing.T) {
	c, p, a := example()
	r, e := Calculate(c, time.Now(), p, a)
	if e != nil {
		t.Fatal(e)
	}
	// NOPAT 150, reinvestment 30, FCFF 120. A flat perpetuity at 10% is worth 1200.
	s := r.Scenarios[1]
	approx(t, s.Forecast[0].NOPAT, 150)
	approx(t, s.Forecast[0].FCFF, 120)
	approx(t, s.EV, 1200)
	approx(t, s.Equity, 1130)
	approx(t, s.PerShare, 113)
	approx(t, *s.Safety, 0)
	approx(t, s.Upside, 0)
	approx(t, *r.ImpliedGrowth, 0)
	approx(t, *r.Sensitivity[4].PerShare, 113)
	if *r.Sensitivity[1].PerShare <= 113 || *r.Sensitivity[7].PerShare >= 113 || r.Scenarios[0].PerShare >= 113 || r.Scenarios[2].PerShare <= 113 {
		t.Fatal("discount/growth ordering")
	}
	a.Price = 56.5
	r, _ = Calculate(c, time.Now(), p, a)
	approx(t, *r.Scenarios[1].Safety, .5)
	approx(t, r.Scenarios[1].Upside, 1)
}
func TestGuardrails(t *testing.T) {
	c, p, a := example()
	for _, sic := range []string{"6022", "6311", "6798", ""} {
		c.SIC = sic
		if _, e := Calculate(c, time.Now(), p, a); e == nil {
			t.Error(sic)
		}
	}
	c.SIC = "3823"
	for _, alter := range []func(*Assumptions){func(a *Assumptions) { a.WACC = a.Terminal }, func(a *Assumptions) { a.Shares = 0 }, func(a *Assumptions) { a.Years = 0 }, func(a *Assumptions) { a.Margin = -.2 }, func(a *Assumptions) { a.Bear = a.Bull + 1 }, func(a *Assumptions) { a.Price = math.NaN() }} {
		v := a
		alter(&v)
		if _, e := Calculate(c, time.Now(), p, v); e == nil {
			t.Fatal(v)
		}
	}
	a.Price = 100000
	r, e := Calculate(c, time.Now(), p, a)
	if e != nil || r.ImpliedGrowth != nil {
		t.Fatal("unbounded reverse DCF")
	}
	a.Debt = 1e7
	r, _ = Calculate(c, time.Now(), p, a)
	if r.Scenarios[1].Safety != nil {
		t.Fatal("negative equity safety")
	}
	a.WACC = .025
	a.Terminal = .02
	r, e = Calculate(c, time.Now(), p, a)
	if e != nil || r.Sensitivity[0].PerShare != nil {
		t.Fatalf("invalid sensitivity spread %+v %v", r.Sensitivity, e)
	}
}
