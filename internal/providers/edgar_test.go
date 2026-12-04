package providers

import (
	"context"
	"errors"
	"hypnoshroom.local/research/datasets"
	"hypnoshroom.local/research/internal/statements"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestHTTPPolicy(t *testing.T) {
	if _, e := NewHTTPReader("anonymous"); e == nil {
		t.Fatal("missing identity")
	}
	h, _ := NewHTTPReader("Unit Test test@example.org")
	h.Interval = 6 * time.Millisecond
	h.Backoff = time.Millisecond
	attempts := []time.Time{}
	h.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.UserAgent() != h.Agent {
			t.Fatal("missing contact")
		}
		attempts = append(attempts, time.Now())
		code := 200
		if len(attempts) == 1 {
			code = 429
		}
		return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("raw"))}, nil
	})
	for i := 0; i < 2; i++ {
		b, e := h.Read(context.Background(), "path")
		if string(b) != "raw" || e != nil {
			t.Fatal(e)
		}
	}
	if len(attempts) != 2 || attempts[1].Sub(attempts[0]) < 5*time.Millisecond {
		t.Fatalf("retry/limit/cache %v", attempts)
	}
	h.Client.Transport = transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	if _, e := h.Read(context.Background(), "other"); e == nil {
		t.Fatal("403 should fail")
	}
}
func TestFixtureNormalization(t *testing.T) {
	raw := map[string][]byte{}
	b, e := (EDGAR{datasets.Reader{}, "fixture"}).Load(context.Background(), "0000000000", func(_ context.Context, d Document) error { raw[d.Hash] = d.Bytes; return nil })
	if e != nil {
		t.Fatal(e)
	}
	if len(raw) != 2 || len(b.Facts) != 85 {
		t.Fatalf("%d %d", len(raw), len(b.Facts))
	}
	ps := statements.History(b.Facts, time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC))
	if ps[0].Facts["operating_income"].Value != "46000000" {
		t.Fatal(ps[0])
	}
	ps = statements.History(b.Facts, time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC))
	f := ps[0].Facts["operating_income"]
	if f.Value != "44000000" || f.Form != "10-K/A" || raw[f.Hash] == nil || raw[f.SubmissionHash] == nil {
		t.Fatal(f)
	}
	if ps[0].Facts["shares_basic_average"].Unit != "shares" {
		t.Fatal("share unit")
	}
}

type readFn func(context.Context, string) ([]byte, error)

func (f readFn) Read(ctx context.Context, path string) ([]byte, error) { return f(ctx, path) }
func TestUnitsMissingAcceptanceAndYTD(t *testing.T) {
	reader := readFn(func(_ context.Context, p string) ([]byte, error) {
		if strings.HasPrefix(p, "submissions") {
			return []byte(`{"cik":"123","name":"Test"}`), nil
		}
		return []byte(`{"cik":123,"facts":{"us-gaap":{"NetCashProvidedByUsedInOperatingActivities":{"units":{"EUR":[{"val":400}],"USD":[{"val":24,"start":"2023-01-01","end":"2023-09-30","filed":"2023-11-01","form":"10-Q","accn":"0000000123-23-000001"}]}}}}}`), nil
	})
	b, e := (EDGAR{reader, "sec"}).Load(context.Background(), "0000000123", func(context.Context, Document) error { return nil })
	if e != nil {
		t.Fatal(e)
	}
	if len(b.Facts) != 1 {
		t.Fatal(b.Facts)
	}
	f := b.Facts[0]
	if f.Available.Format(time.RFC3339) != "2023-11-02T04:00:00Z" || len(statements.History(b.Facts, time.Now())) != 0 {
		t.Fatal(f)
	}
	_, e = (EDGAR{reader, "sec"}).Load(context.Background(), "0000000123", func(context.Context, Document) error { return errors.New("archive down") })
	if e == nil {
		t.Fatal("lost original")
	}
}
func TestLiveEDGAR(t *testing.T) {
	agent := os.Getenv("LIVE_SEC_USER_AGENT")
	if agent == "" {
		t.Skip("opt-in live SEC request requires operator contact")
	}
	reader, e := NewHTTPReader(agent)
	if e != nil {
		t.Fatal(e)
	}
	b, e := (EDGAR{reader, "sec"}).Load(context.Background(), "0000320193", func(context.Context, Document) error { return nil })
	if e != nil {
		t.Fatal(e)
	}
	periods := statements.History(b.Facts, time.Now())
	if len(periods) == 0 || periods[0].Facts["revenue"].Value == "" {
		t.Fatal("missing annual USD revenue")
	}
}
