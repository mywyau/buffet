package datasets

import (
	"context"
	"embed"
	"errors"
)

//go:embed fixture/*.json
var files embed.FS

type Reader struct{}

func (Reader) Read(_ context.Context, path string) ([]byte, error) {
	switch path {
	case "submissions/CIK0000000000.json":
		return files.ReadFile("fixture/submissions.json")
	case "api/xbrl/companyfacts/CIK0000000000.json":
		return files.ReadFile("fixture/companyfacts.json")
	}
	return nil, errors.New("unknown fixture endpoint")
}
