package statements

import (
	"math"
	"math/big"
	"sort"
	"strconv"
	"time"
)

type Mapping struct {
	Metric, Unit, Tag string
	Instant           bool
	Priority          int
}

// Preference is used only within the same filing vintage. Distinct debt components are never synonyms.
var Mappings = []Mapping{
	{"revenue", "USD", "us-gaap:RevenueFromContractWithCustomerExcludingAssessedTax", false, 0},
	{"revenue", "USD", "us-gaap:SalesRevenueNet", false, 1}, {"revenue", "USD", "us-gaap:Revenues", false, 2},
	{"gross_profit", "USD", "us-gaap:GrossProfit", false, 0}, {"operating_income", "USD", "us-gaap:OperatingIncomeLoss", false, 0},
	{"net_income", "USD", "us-gaap:NetIncomeLoss", false, 0},
	{"operating_cash", "USD", "us-gaap:NetCashProvidedByUsedInOperatingActivities", false, 0},
	{"capex", "USD", "us-gaap:PaymentsToAcquirePropertyPlantAndEquipment", false, 0},
	{"tax_expense", "USD", "us-gaap:IncomeTaxExpenseBenefit", false, 0},
	{"pretax_income", "USD", "us-gaap:IncomeLossFromContinuingOperationsBeforeIncomeTaxesExtraordinaryItemsNoncontrollingInterest", false, 0},
	{"commercial_paper", "USD", "us-gaap:CommercialPaper", true, 0},
	{"short_borrowings", "USD", "us-gaap:ShortTermBorrowings", true, 0},
	{"current_term_debt", "USD", "us-gaap:LongTermDebtCurrent", true, 0},
	{"noncurrent_term_debt", "USD", "us-gaap:LongTermDebtNoncurrent", true, 0},
	{"securities_current", "USD", "us-gaap:MarketableSecuritiesCurrent", true, 0},
	{"securities_noncurrent", "USD", "us-gaap:MarketableSecuritiesNoncurrent", true, 0},
	{"assets", "USD", "us-gaap:Assets", true, 0}, {"liabilities", "USD", "us-gaap:Liabilities", true, 0},
	{"equity_including_nci", "USD", "us-gaap:StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest", true, 0},
	{"current_assets", "USD", "us-gaap:AssetsCurrent", true, 0}, {"current_liabilities", "USD", "us-gaap:LiabilitiesCurrent", true, 0},
	{"cash", "USD", "us-gaap:CashAndCashEquivalentsAtCarryingValue", true, 0},
	{"shares_outstanding", "shares", "dei:EntityCommonStockSharesOutstanding", true, 0},
	{"shares_basic_average", "shares", "us-gaap:WeightedAverageNumberOfSharesOutstandingBasic", false, 0},
	{"shares_diluted_average", "shares", "us-gaap:WeightedAverageNumberOfDilutedSharesOutstanding", false, 0},
}

type Fact struct {
	Metric         string    `json:"metric"`
	Tag            string    `json:"tag"`
	Unit           string    `json:"unit"`
	Start          string    `json:"start,omitempty"`
	End            string    `json:"end"`
	Form           string    `json:"form"`
	Accession      string    `json:"accession"`
	Filed          string    `json:"filed"`
	Available      time.Time `json:"available"`
	Basis          string    `json:"basis"`
	Value          string    `json:"value"`
	Hash           string    `json:"hash"`
	SubmissionHash string    `json:"submissionHash,omitempty"`
	FY             *int      `json:"fy,omitempty"`
	FP             string    `json:"fp,omitempty"`
	Priority       int       `json:"-"`
}

func (f Fact) Number() float64 {
	n, e := strconv.ParseFloat(f.Value, 64)
	if e != nil {
		return math.NaN()
	}
	return n
}

// Decimal comparison preserves distinctions beyond binary64 precision.
func sameValue(a, b string) bool {
	if a == b {
		return true
	}
	x, ok := new(big.Rat).SetString(a)
	y, valid := new(big.Rat).SetString(b)
	return ok && valid && x.Cmp(y) == 0
}

type Period struct {
	Start    string          `json:"start"`
	End      string          `json:"end"`
	Facts    map[string]Fact `json:"facts"`
	Warnings []string        `json:"warnings"`
}

func Annual(start, end string) bool {
	s, e1 := time.Parse(time.DateOnly, start)
	e, e2 := time.Parse(time.DateOnly, end)
	days := int(e.Sub(s).Hours()/24) + 1
	return e1 == nil && e2 == nil && days >= 350 && days <= 380
}

// History selects eligible flow intervals first, then attaches matching instants.
func History(facts []Fact, cutoff time.Time) []Period {
	periods := map[[2]string]bool{}
	byDate := map[string][]Fact{}
	for _, f := range facts {
		if f.Available.After(cutoff) || (f.Form != "10-K" && f.Form != "10-K/A") {
			continue
		}
		if f.Start != "" && !Annual(f.Start, f.End) {
			continue
		}
		if f.Start != "" {
			periods[[2]string{f.Start, f.End}] = true
		}
		byDate[f.End] = append(byDate[f.End], f)
	}
	out := []Period{}
	for key := range periods {
		p := Period{Start: key[0], End: key[1], Facts: map[string]Fact{}, Warnings: []string{}}
		conflict := map[string]bool{}
		for _, f := range byDate[p.End] {
			if f.Start != "" && f.Start != p.Start {
				continue
			}
			old, ok := p.Facts[f.Metric]
			if !ok || f.Available.After(old.Available) || (f.Available.Equal(old.Available) && f.Priority < old.Priority) {
				p.Facts[f.Metric] = f
				conflict[f.Metric] = false
			} else if f.Available.Equal(old.Available) && f.Priority == old.Priority {
				if !sameValue(f.Value, old.Value) {
					conflict[f.Metric] = true
				} else if f.Accession > old.Accession {
					p.Facts[f.Metric] = f
				}
			}
		}
		for m, v := range conflict {
			if v {
				delete(p.Facts, m)
				p.Warnings = append(p.Warnings, "Conflicting observations for "+m)
			}
		}
		a, aok := p.Facts["assets"]
		l, lok := p.Facts["liabilities"]
		e, eok := p.Facts["equity_including_nci"]
		if aok && lok && eok && math.Abs(a.Number()-l.Number()-e.Number()) > math.Max(1, math.Abs(a.Number())*0.001) {
			p.Warnings = append(p.Warnings, "Reported assets and liabilities plus equity differ by more than 0.1%.")
		}
		sort.Strings(p.Warnings)
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].End == out[j].End {
			return out[i].Start > out[j].Start
		}
		return out[i].End > out[j].End
	})
	return out
}

// Snapshot keeps cover-page share counts on their own measurement date.
type Snapshot struct {
	Periods        []Period
	ReportedShares *Fact
}

func Select(facts []Fact, cutoff time.Time) Snapshot {
	s := Snapshot{Periods: History(facts, cutoff)}
	var best *Fact
	ambiguous := false
	for i := range facts {
		f := &facts[i]
		if f.Metric != "shares_outstanding" || f.Unit != "shares" || f.Start != "" || f.Available.After(cutoff) || f.End > cutoff.UTC().Format(time.DateOnly) {
			continue
		}
		switch f.Form {
		case "10-Q", "10-Q/A", "10-K", "10-K/A":
		default:
			continue
		}
		if best == nil || f.End > best.End || (f.End == best.End && f.Available.After(best.Available)) {
			best = f
			ambiguous = false
		} else if f.End == best.End && f.Available.Equal(best.Available) {
			if !sameValue(f.Value, best.Value) {
				ambiguous = true
			} else if f.Accession > best.Accession {
				best = f
			}
		}
	}
	if best != nil && !ambiguous && best.Number() > 0 {
		s.ReportedShares = best
	}
	return s
}
