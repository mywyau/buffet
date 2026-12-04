package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"hypnoshroom.local/research/internal/fundamentals"
	"hypnoshroom.local/research/internal/securities"
	"hypnoshroom.local/research/internal/statements"
	"hypnoshroom.local/research/internal/store"
	"hypnoshroom.local/research/internal/valuation"
)

type researchView struct {
	Company     securities.Company     `json:"company"`
	AsOf        time.Time              `json:"asOf"`
	Periods     []periodView           `json:"periods"`
	Applicable  bool                   `json:"applicable"`
	Review      *securities.Review     `json:"review,omitempty"`
	Suggestions []valuation.Suggestion `json:"suggestions"`
	BasisHash   string                 `json:"basisHash"`
}

func digest(v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
func (a api) basis(w http.ResponseWriter, r *http.Request) (researchView, bool) {
	var v researchView
	if id := r.URL.Query().Get("basisId"); id != "" {
		doc, ok := a.readDocument(w, r, id)
		if !ok {
			return v, false
		}
		var d struct {
			Snapshot researchView `json:"snapshot"`
		}
		if e := json.Unmarshal(doc, &d); e != nil {
			dbError(w, e)
			return v, false
		}
		t, e := time.Parse(time.RFC3339, r.URL.Query().Get("asOf"))
		if e != nil || !t.Equal(d.Snapshot.AsOf) {
			fail(w, 422, "Use the saved filing cutoff when editing a copy")
			return v, false
		}
		return d.Snapshot, true
	}
	c, s, t, ok := a.history(w, r)
	if !ok {
		return v, false
	}
	v = researchView{Company: c, AsOf: t, Periods: []periodView{}, Applicable: c.Applicable(), Review: c.ModelReview(), Suggestions: valuation.Suggestions(c, s)}
	for _, p := range s.Periods {
		v.Periods = append(v.Periods, periodView{p, fundamentals.Calculate(p)})
	}
	v.BasisHash = digest(v)
	return v, true
}

var assumptionKeys = []string{"years", "bear", "base", "bull", "margin", "tax", "reinvestment", "wacc", "terminal", "excessCash", "debt", "otherClaims", "shares", "price"}

type preview struct {
	valuation.Result
	PreviewHash string `json:"previewHash"`
}

func calculate(w http.ResponseWriter, v researchView, fields map[string]*json.RawMessage) (p preview, ok bool) {
	for _, k := range assumptionKeys {
		if fields[k] == nil {
			fail(w, 422, "Missing analyst assumption: "+k)
			return
		}
	}
	var config valuation.Assumptions
	data, _ := json.Marshal(fields)
	if len(fields) != len(assumptionKeys) || json.Unmarshal(data, &config) != nil {
		fail(w, 400, "Expected numeric valuation assumptions")
		return
	}
	if len(v.Periods) == 0 {
		fail(w, 422, "No annual statements by cutoff")
		return
	}
	if len(v.Periods) > 1 && v.Periods[0].End == v.Periods[1].End {
		fail(w, 422, "Ambiguous annual revenue period")
		return
	}
	result, e := valuation.Calculate(v.Company, v.AsOf, v.Periods[0].Period, config)
	if e != nil {
		fail(w, 422, e.Error())
		return
	}
	return preview{result, digest([]any{v.BasisHash, result})}, true
}

type choice struct {
	Kind            string   `json:"kind"`
	ReserveMillions *float64 `json:"reserveMillions,omitempty"`
	Current         bool     `json:"current,omitempty"`
	Noncurrent      bool     `json:"noncurrent,omitempty"`
}
type evidence struct {
	choice
	Method  string            `json:"method"`
	Sources []statements.Fact `json:"sources,omitempty"`
}

func explain(v researchView, key string, value float64, c choice) (e evidence, err error) {
	e.choice = c
	if key != "excessCash" || c.Kind != "worksheet" {
		if c.ReserveMillions != nil || c.Current || c.Noncurrent {
			return e, errors.New("unexpected cash worksheet inputs")
		}
	}
	switch c.Kind {
	case "manual":
		e.Method = "Entered by analyst."
	case "starting":
		defaults := map[string]float64{"years": 5, "bear": .01, "base": .05, "bull": .09, "margin": .18, "tax": .25, "reinvestment": .3, "wacc": .1, "terminal": .02}
		if n, ok := defaults[key]; !ok || n != value {
			return e, errors.New("value differs from the starting assumption")
		}
		e.Method = "Editable starting assumption."
	case "fixture":
		defaults := map[string]float64{"price": 32, "shares": 10000000, "debt": 42000000, "excessCash": 20000000, "otherClaims": 0}
		if n, ok := defaults[key]; !ok || n != value || v.Company.Source != "fixture" {
			return e, errors.New("fixture origin requires a synthetic issuer")
		}
		e.Method = "Synthetic example input."
	case "filing":
		for _, s := range v.Suggestions {
			if s.Field == key && (value == s.Value || (key != "shares" && math.Abs(value-s.Value) <= 5.01e-9)) {
				e.Method = s.Method
				e.Sources = s.Sources
				return e, nil
			}
		}
		return e, errors.New("value does not match the filing suggestion")
	case "worksheet":
		var keys []string
		switch key {
		case "debt":
			p := v.Periods[0]
			short := "short_borrowings"
			if _, ok := p.Facts[short]; !ok {
				for _, warning := range p.Warnings {
					if warning == "Conflicting observations for short_borrowings" {
						return e, errors.New("conflicting borrowings")
					}
				}
				short = "commercial_paper"
			}
			keys = []string{short, "current_term_debt", "noncurrent_term_debt"}
			e.Method = "Sum of reported borrowing components."
		case "excessCash":
			if c.ReserveMillions == nil || *c.ReserveMillions < 0 || math.IsInf(*c.ReserveMillions*1e6, 0) {
				return e, errors.New("enter a valid operating reserve")
			}
			keys = []string{"cash"}
			if c.Current {
				keys = append(keys, "securities_current")
			}
			if c.Noncurrent {
				keys = append(keys, "securities_noncurrent")
			}
			e.Method = fmt.Sprintf("Selected cash and investments less an analyst reserve of %g million USD, floored at zero.", *c.ReserveMillions)
		default:
			return e, errors.New("unsupported worksheet field")
		}
		var sum float64
		for _, k := range keys {
			f, ok := v.Periods[0].Facts[k]
			if !ok || f.Start != "" || f.End != v.Periods[0].End || f.Unit != "USD" || f.Accession == "" || !(f.Number() >= 0) || (len(e.Sources) > 0 && f.Accession != e.Sources[0].Accession) {
				return e, errors.New("incomplete or incompatible filing balances")
			}
			sum += f.Number()
			e.Sources = append(e.Sources, f)
		}
		if c.ReserveMillions != nil {
			sum = math.Max(0, sum-*c.ReserveMillions*1e6)
		}
		if math.Abs(value-sum) > math.Max(.000001, math.Abs(sum)*1e-15) {
			return e, errors.New("value differs from the worksheet")
		}
	default:
		return e, errors.New("unknown input origin")
	}
	return e, nil
}

type savedDocument struct {
	Name      string              `json:"name"`
	PriceDate string              `json:"priceDate"`
	Snapshot  researchView        `json:"snapshot"`
	Result    preview             `json:"result"`
	Origins   map[string]evidence `json:"origins"`
}

func (a api) saveValuation(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string                      `json:"name"`
		PriceDate   string                      `json:"priceDate"`
		BasisHash   string                      `json:"basisHash"`
		PreviewHash string                      `json:"previewHash"`
		Assumptions map[string]*json.RawMessage `json:"assumptions"`
		Origins     map[string]choice           `json:"origins"`
	}
	if !decode(w, r, &req) {
		return
	}
	v, ok := a.basis(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(req.Name)
	date, err := time.Parse(time.DateOnly, req.PriceDate)
	if name == "" || utf8.RuneCountInString(name) > 100 || err != nil || date.After(v.AsOf) {
		fail(w, 422, "Enter a name of up to 100 characters and a quote date on or before the cutoff")
		return
	}
	p, ok := calculate(w, v, req.Assumptions)
	if !ok {
		return
	}
	if req.BasisHash != v.BasisHash || req.PreviewHash != p.PreviewHash {
		fail(w, 409, "The filing inputs or preview changed. Reload and review before saving.")
		return
	}
	origins := map[string]evidence{}
	if len(req.Origins) != len(assumptionKeys) {
		fail(w, 422, "Supply an origin for every input")
		return
	}
	for _, k := range assumptionKeys {
		var n float64
		if err := json.Unmarshal(*req.Assumptions[k], &n); err != nil {
			fail(w, 422, "Invalid number")
			return
		}
		note, err := explain(v, k, n, req.Origins[k])
		if err != nil {
			fail(w, 422, k+": "+err.Error())
			return
		}
		origins[k] = note
	}
	data, e := json.Marshal(savedDocument{name, req.PriceDate, v, p, origins})
	if e != nil {
		dbError(w, e)
		return
	}
	entry, e := store.SaveValuation(r.Context(), a.db, v.Company.CIK, name, data)
	if errors.Is(e, pgx.ErrNoRows) {
		fail(w, 409, "A saved valuation already has that name for this company")
		return
	}
	if e != nil {
		dbError(w, e)
		return
	}
	send(w, 201, entry)
}
func (a api) readDocument(w http.ResponseWriter, r *http.Request, idText string) (json.RawMessage, bool) {
	id, e := strconv.ParseInt(idText, 10, 64)
	if !securities.ValidCIK(r.PathValue("cik")) || e != nil || id <= 0 {
		fail(w, 400, "Invalid issuer or saved valuation ID")
		return nil, false
	}
	d, e := store.ReadValuation(r.Context(), a.db, r.PathValue("cik"), id)
	if e != nil {
		dbError(w, e)
		return nil, false
	}
	return d, true
}
