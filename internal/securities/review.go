package securities

// A reviewed issuer profile identifies material businesses that a primary SIC can hide.
// The profile describes a modelling method. Dated financial amounts come from filings.
type Factor struct {
	Name      string   `json:"name"`
	Treatment string   `json:"treatment"`
	Inputs    []string `json:"inputs"`
}

const IndustrialFinanceModel = "industrial-finance"

type Review struct {
	Model       string   `json:"model"`
	FinanceUnit string   `json:"financeUnit"`
	Method      string   `json:"method"`
	Reason      string   `json:"reason"`
	Factors     []Factor `json:"factors"`
}

var reviewedIssuers = map[string]Review{
	"0000037996": {
		Model: IndustrialFinanceModel, FinanceUnit: "Ford Credit", Method: "Sum of the parts", Reason: "Ford sells vehicles and finances customers and dealers through Ford Credit. Its consolidated accounts combine a manufacturer and a lender.",
		Factors: []Factor{
			{"Vehicle operations", "Estimate the value of operations excluding Ford Credit. Reconcile operating cash, debt, pension and lease adjustments once.", []string{"Operating cash flows excluding Ford Credit", "Industrial excess cash and debt", "Pension and lease treatment"}},
			{"Ford Credit", "Estimate the lender’s equity value separately. Its borrowings fund loans and leases. Subtracting those borrowings again in the industrial bridge would double count them.", []string{"Ford Credit equity", "Sustainable earnings after credit losses", "Return required by equity investors"}},
			{"Common shareholders", "Add the two equity values, reconcile corporate adjustments and divide by shares with equivalent economic rights.", []string{"Corporate adjustments outside both segments", "Common and Class B shares and their rights"}},
		},
	},
}

func (c Company) ModelReview() *Review {
	r, ok := reviewedIssuers[c.CIK]
	if !ok {
		return nil
	}
	return &r
}
