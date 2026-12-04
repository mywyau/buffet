package store

import (
	"bytes"
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	"hypnoshroom.local/research/internal/providers"
	"io"
	"net/http"
	"strings"
	"testing"
)

type archiveTransport func(*http.Request) (*http.Response, error)

func (f archiveTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestRawArchiveRoundTrip(t *testing.T) {
	doc := providers.NewDocument("fixture.json", []byte("{ \"original\" : true }\n"))
	var stored []byte
	transport := archiveTransport(func(r *http.Request) (*http.Response, error) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=local/") {
			t.Fatal("missing S3 SigV4")
		}
		if r.URL.Path != "/raw/"+doc.Hash+".json" {
			t.Fatal(r.URL.Path)
		}
		if r.Method == "PUT" {
			if r.Header.Get("X-Amz-Content-Sha256") != doc.Hash {
				t.Fatal("wrong payload hash")
			}
			var e error
			stored, e = io.ReadAll(r.Body)
			if e != nil {
				t.Fatal(e)
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(stored))}, nil
	})
	o := Objects{Endpoint: "https://objects.test", Bucket: "raw", Credentials: aws.Credentials{AccessKeyID: "local", SecretAccessKey: "test"}, Client: &http.Client{Transport: transport}}
	if e := o.Put(context.Background(), doc); e != nil {
		t.Fatal(e)
	}
	b, e := o.Get(context.Background(), doc.Hash)
	if e != nil || !bytes.Equal(b, doc.Bytes) {
		t.Fatal(string(b), e)
	}
	stored = []byte("corrupt")
	if _, e = o.Get(context.Background(), doc.Hash); e == nil {
		t.Fatal("unverified bytes returned")
	}
}
