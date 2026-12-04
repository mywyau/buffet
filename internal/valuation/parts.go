package valuation

import (
	"errors"
	"hypnoshroom.local/research/internal/securities"
)

// Segment estimates share one valuation date. Amounts and shares use unscaled units.
type PartsInputs struct {
	IndustrialEV   *float64 `json:"industrialEV"`
	IndustrialCash *float64 `json:"industrialCash"`
	IndustrialDebt *float64 `json:"industrialDebt"`
	FinanceEquity  *float64 `json:"financeEquity"`
	OtherClaims    *float64 `json:"otherClaims"`
	Shares         *float64 `json:"shares"`
}
type PartsResult struct {
	IndustrialEquity float64 `json:"industrialEquity"`
	CombinedEquity   float64 `json:"combinedEquity"`
	PerShare         float64 `json:"perShare"`
}

func CombineParts(c securities.Company, a PartsInputs) (r PartsResult, err error) {
	review := c.ModelReview()
	if review == nil || review.Model != securities.IndustrialFinanceModel {
		return r, errors.New("this issuer has no reviewed industrial and finance segment profile")
	}
	for _, v := range []*float64{a.IndustrialEV, a.IndustrialCash, a.IndustrialDebt, a.FinanceEquity, a.OtherClaims, a.Shares} {
		if v == nil || !between(*v, -1e20, 1e20) {
			return r, errors.New("supply all six finite inputs, including any reviewed zero balances")
		}
	}
	if *a.IndustrialCash < 0 || *a.IndustrialDebt < 0 || !between(*a.Shares, .000001, 1e18) {
		return r, errors.New("cash and debt must be nonnegative and common-equivalent shares positive")
	}
	r.IndustrialEquity = *a.IndustrialEV + *a.IndustrialCash - *a.IndustrialDebt
	r.CombinedEquity = r.IndustrialEquity + *a.FinanceEquity - *a.OtherClaims
	r.PerShare = r.CombinedEquity / *a.Shares
	return r, nil
}
