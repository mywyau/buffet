package providers

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"hypnoshroom.local/research/internal/securities"
	"hypnoshroom.local/research/internal/statements"
	"io"
	"math"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Document struct {
	Endpoint, Hash string
	Bytes          []byte
}

func NewDocument(path string, b []byte) Document {
	return Document{path, fmt.Sprintf("%x", sha256.Sum256(b)), b}
}

type Bundle struct {
	Company securities.Company
	Docs    []Document
	Facts   []statements.Fact
}
type Reader interface {
	Read(context.Context, string) ([]byte, error)
}
type Archive func(context.Context, Document) error
type Provider interface {
	Load(context.Context, string, Archive) (Bundle, error)
}
type EDGAR struct {
	Reader Reader
	Source string
}
type filingColumns struct {
	Accession []string `json:"accessionNumber"`
	Accepted  []string `json:"acceptanceDateTime"`
}
type submission struct {
	CIK                       string
	Name, SIC, SICDescription string
	Tickers, Exchanges        []string
	Filings                   struct {
		Recent filingColumns
		Files  []struct{ Name string }
	}
}
type reported struct {
	Start, End, Form, Accn, Filed, FP string
	FY                                *int
	Val                               json.Number
}
type companyFacts struct {
	CIK   int64
	Facts map[string]map[string]struct{ Units map[string][]reported }
}

var accession = regexp.MustCompile(`^[0-9]{10}-[0-9]{2}-[0-9]{6}$`)
var shard = regexp.MustCompile(`^CIK[0-9]{10}-submissions-[0-9]{3}\.json$`)
var eastern, _ = time.LoadLocation("America/New_York")

type acceptance struct {
	at   time.Time
	hash string
}

func accepted(cols filingColumns, hash string, dates map[string]acceptance) error {
	if len(cols.Accepted) != len(cols.Accession) {
		return errors.New("unaligned submission columns")
	}
	for i, id := range cols.Accession {
		if cols.Accepted[i] == "" {
			continue
		}
		t, e := time.Parse(time.RFC3339, cols.Accepted[i])
		if e != nil {
			return fmt.Errorf("invalid acceptance for %s", id)
		}
		dates[id] = acceptance{t.UTC(), hash}
	}
	return nil
}
func (e EDGAR) Load(ctx context.Context, cik string, archive Archive) (Bundle, error) {
	b := Bundle{}
	if !securities.ValidCIK(cik) {
		return b, errors.New("invalid CIK")
	}
	fetch := func(path string, v any) (Document, error) {
		data, err := e.Reader.Read(ctx, path)
		if err != nil {
			return Document{}, err
		}
		d := NewDocument(path, data)
		if err = archive(ctx, d); err != nil {
			return d, err
		}
		b.Docs = append(b.Docs, d)
		return d, json.Unmarshal(data, v)
	}
	var s submission
	primary, err := fetch("submissions/CIK"+cik+".json", &s)
	if err != nil {
		return b, err
	}
	id, err := strconv.ParseUint(s.CIK, 10, 64)
	if err != nil || fmt.Sprintf("%010d", id) != cik || s.Name == "" {
		return b, errors.New("submission identity mismatch")
	}
	b.Company = securities.Company{CIK: cik, Name: s.Name, SIC: s.SIC, Industry: s.SICDescription, Tickers: s.Tickers, Exchanges: s.Exchanges, Source: e.Source}
	if b.Company.Tickers == nil {
		b.Company.Tickers = []string{}
	}
	if b.Company.Exchanges == nil {
		b.Company.Exchanges = []string{}
	}
	dates := map[string]acceptance{}
	if err = accepted(s.Filings.Recent, primary.Hash, dates); err != nil {
		return b, err
	}
	var cf companyFacts
	d, err := fetch("api/xbrl/companyfacts/CIK"+cik+".json", &cf)
	if err != nil {
		return b, err
	}
	if fmt.Sprintf("%010d", cf.CIK) != cik || len(cf.Facts) == 0 {
		return b, errors.New("companyfacts identity or taxonomy missing")
	}
	for _, file := range s.Filings.Files {
		if !shard.MatchString(file.Name) || !strings.HasPrefix(file.Name, "CIK"+cik+"-") {
			return b, errors.New("invalid submission archive reference")
		}
		var c filingColumns
		shardDoc, err := fetch("submissions/"+file.Name, &c)
		if err != nil {
			return b, err
		}
		if err = accepted(c, shardDoc.Hash, dates); err != nil {
			return b, err
		}
	}
	for _, m := range statements.Mappings {
		ns, tag, _ := strings.Cut(m.Tag, ":")
		for _, x := range cf.Facts[ns][tag].Units[m.Unit] {
			if x.Form != "10-K" && x.Form != "10-K/A" && x.Form != "10-Q" && x.Form != "10-Q/A" {
				continue
			}
			n, err := x.Val.Float64()
			if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
				return b, fmt.Errorf("invalid %s numeric fact", m.Tag)
			}
			end, err := time.Parse(time.DateOnly, x.End)
			if err != nil {
				return b, err
			}
			filed, err := time.ParseInLocation(time.DateOnly, x.Filed, eastern)
			if err != nil || !accession.MatchString(x.Accn) || x.End > x.Filed {
				return b, errors.New("invalid filing context")
			}
			if m.Instant != (x.Start == "") {
				continue
			}
			if x.Start != "" {
				start, err := time.Parse(time.DateOnly, x.Start)
				if err != nil || start.After(end) {
					return b, errors.New("invalid duration")
				}
			}
			stamp, ok := dates[x.Accn]
			at := stamp.at
			basis := "SEC acceptance"
			if !ok {
				at = filed.AddDate(0, 0, 1).UTC()
				basis = "Day after filing, New York midnight"
			}
			b.Facts = append(b.Facts, statements.Fact{Metric: m.Metric, Tag: m.Tag, Unit: m.Unit, Start: x.Start, End: x.End, Form: x.Form, Accession: x.Accn, Filed: x.Filed, Available: at, Basis: basis, Value: x.Val.String(), Hash: d.Hash, SubmissionHash: stamp.hash, FY: x.FY, FP: x.FP, Priority: m.Priority})
		}
	}
	if len(b.Facts) == 0 {
		return b, errors.New("no supported USD or shares observations")
	}
	return b, nil
}

const MaxBytes = 100 << 20

type cached struct {
	read  time.Time
	bytes []byte
}

// HTTPReader is owned by one sequential importer. Never run independent request budgets for concurrent jobs.
type HTTPReader struct {
	Client        *http.Client
	Agent         string
	Base          string
	Interval      time.Duration
	Backoff       time.Duration
	cooldownUntil time.Time
	last          time.Time
	cache         map[string]cached
	cacheBytes    int
}

func NewHTTPReader(agent string) (*HTTPReader, error) {
	words := strings.Fields(agent)
	if len(words) < 2 {
		return nil, errors.New("SEC_USER_AGENT must contain your organization and real contact email")
	}
	addr, e := mail.ParseAddress(words[len(words)-1])
	if e != nil || !strings.Contains(addr.Address, "@") {
		return nil, errors.New("invalid SEC contact email")
	}
	return &HTTPReader{Client: &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}, Agent: agent, Base: "https://data.sec.gov/", Interval: 250 * time.Millisecond, Backoff: time.Second, cache: map[string]cached{}}, nil
}
func pause(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
func (h *HTTPReader) Read(ctx context.Context, path string) ([]byte, error) {
	if v, ok := h.cache[path]; ok && time.Since(v.read) < 5*time.Minute {
		return v.bytes, nil
	}
	delay := time.Duration(0)
	for attempt := 0; attempt < 4; attempt++ {
		if err := pause(ctx, max(delay, time.Until(h.last.Add(h.Interval)), time.Until(h.cooldownUntil))); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, "GET", h.Base+path, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", h.Agent)
		h.last = time.Now()
		resp, err := h.Client.Do(req)
		delay = h.Backoff << attempt
		if err != nil {
			if attempt == 3 {
				return nil, err
			}
			continue
		}
		if resp.StatusCode != 200 {
			resp.Body.Close()
			if resp.StatusCode != 429 && resp.StatusCode < 500 {
				return nil, fmt.Errorf("SEC returned HTTP %d for %s", resp.StatusCode, path)
			}
			if retry := resp.Header.Get("Retry-After"); retry != "" {
				if n, e := strconv.Atoi(retry); e == nil && n >= 0 {
					if n > 120 {
						h.cooldownUntil = time.Unix(time.Now().Unix()+int64(min(n, 2147483647)), 0)
						return nil, errors.New("SEC requested extended cooldown; retry later")
					}
					delay = max(delay, time.Duration(n)*time.Second)
				} else if t, e := http.ParseTime(retry); e == nil {
					delay = max(delay, time.Until(t))
				}
			}
			h.cooldownUntil = time.Now().Add(delay)
			if attempt == 3 {
				return nil, fmt.Errorf("SEC returned HTTP %d after retries", resp.StatusCode)
			}
			continue
		}
		data, e := io.ReadAll(io.LimitReader(resp.Body, MaxBytes+1))
		resp.Body.Close()
		if e != nil {
			if attempt == 3 {
				return nil, e
			}
			continue
		}
		if len(data) > MaxBytes {
			return nil, errors.New("response exceeds size limit")
		}
		if h.cacheBytes+len(data) > MaxBytes {
			h.cache = map[string]cached{}
			h.cacheBytes = 0
		}
		if old, ok := h.cache[path]; ok {
			h.cacheBytes -= len(old.bytes)
		}
		h.cache[path] = cached{time.Now(), data}
		h.cacheBytes += len(data)
		return data, nil
	}
	return nil, errors.New("SEC retries exhausted")
}
