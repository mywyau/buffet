package statements

import (
	"testing"
	"time"
)

func TestPointInTimeRevisionAndIntervals(t *testing.T) {
	first := time.Date(2024, 2, 1, 18, 0, 0, 0, time.UTC)
	later := first.AddDate(0, 2, 0)
	f := Fact{Metric: "revenue", Form: "10-K", Start: "2023-01-01", End: "2023-12-31", Value: "100", Unit: "USD", Available: first}
	revised := f
	revised.Form = "10-K/A"
	revised.Value = "85"
	revised.Available = later
	instant := f
	instant.Metric = "cash"
	instant.Start = ""
	instant.Value = "12"
	ytd := f
	ytd.Start = "2023-04-01"
	ytd.Value = "60"
	q := f
	q.Start = "2023-10-01"
	q.Value = "24"
	other := instant
	other.End = "2024-03-31"
	other.Value = "88"
	data := []Fact{f, f, revised, instant, ytd, q, other}
	if ps := History(data, first.Add(-time.Second)); len(ps) != 0 {
		t.Fatal(ps)
	}
	for _, s := range []struct {
		when time.Time
		want string
	}{{first, "100"}, {later.Add(-1), "100"}, {later, "85"}} {
		p := History(data, s.when)
		if len(p) != 1 || p[0].Facts["revenue"].Value != s.want || p[0].Facts["cash"].Value != "12" {
			t.Fatalf("%+v", p)
		}
	}
}
func TestAmbiguityAndPriorities(t *testing.T) {
	f := Fact{Metric: "revenue", Form: "10-K", Start: "2022-12-25", End: "2023-12-30", Value: "100"}
	v := f
	v.Value = "90"
	v.Priority = 1
	if History([]Fact{v, f}, time.Now())[0].Facts["revenue"].Value != "100" {
		t.Fatal("tag priority")
	}
	v.Priority = 0
	p := History([]Fact{v, f}, time.Now())[0]
	if _, ok := p.Facts["revenue"]; ok || len(p.Warnings) == 0 {
		t.Fatal("conflicting duplicate was selected")
	}
}
func TestBalanceIdentity(t *testing.T) {
	f := Fact{Metric: "revenue", Form: "10-K", Start: "2023-01-01", End: "2023-12-31", Value: "100"}
	data := []Fact{f}
	for _, k := range []string{"assets", "liabilities", "equity_including_nci"} {
		b := f
		b.Metric = k
		b.Start = ""
		data = append(data, b)
	}
	if len(History(data, time.Now())[0].Warnings) == 0 {
		t.Fatal("missing balance warning")
	}
}
