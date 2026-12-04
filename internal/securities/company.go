package securities

import (
	"regexp"
	"strconv"
	"strings"
)

const FixtureCIK = "0000000000"

var ValidCIK = regexp.MustCompile("^[0-9]{10}$").MatchString

type Company struct {
	CIK       string   `json:"cik"`
	Name      string   `json:"name"`
	SIC       string   `json:"sic"`
	Industry  string   `json:"industry"`
	Tickers   []string `json:"tickers"`
	Exchanges []string `json:"exchanges"`
	Source    string   `json:"source"`
}

func (c Company) Applicable() bool {
	sic, err := strconv.Atoi(c.SIC)
	return c.ModelReview() == nil && err == nil && sic >= 100 && sic < 9000 && !(sic >= 6000 && sic < 7000) && sic != 6770 && len(c.Tickers) == 1 && !strings.Contains(strings.ToLower(c.Industry), "real estate investment trust")
}
