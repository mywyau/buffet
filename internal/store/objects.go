package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"hypnoshroom.local/research/internal/providers"
	"io"
	"net/http"
	"os"
	"time"
)

type Objects struct {
	Endpoint, Bucket string
	Credentials      aws.Credentials
	Client           *http.Client
}

func LocalObjects() Objects {
	return Objects{os.Getenv("S3_ENDPOINT"), os.Getenv("S3_BUCKET"), aws.Credentials{AccessKeyID: os.Getenv("AWS_ACCESS_KEY_ID"), SecretAccessKey: os.Getenv("AWS_SECRET_ACCESS_KEY")}, &http.Client{Timeout: 60 * time.Second}}
}
func (o Objects) request(ctx context.Context, method, key string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, o.Endpoint+"/"+o.Bucket+"/"+key, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(body))
	req.Header.Set("X-Amz-Content-Sha256", hash)
	if err = v4.NewSigner().SignHTTP(ctx, o.Credentials, req, hash, "s3", "us-east-1", time.Now()); err != nil {
		return nil, err
	}
	res, err := o.Client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode/100 != 2 {
		res.Body.Close()
		return nil, fmt.Errorf("archive %s returned HTTP %d", method, res.StatusCode)
	}
	return res, nil
}
func (o Objects) Put(ctx context.Context, d providers.Document) error {
	res, err := o.request(ctx, "PUT", d.Hash+".json", d.Bytes)
	if err != nil {
		return err
	}
	return res.Body.Close()
}
func (o Objects) Get(ctx context.Context, hash string) ([]byte, error) {
	res, err := o.request(ctx, "GET", hash+".json", nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, providers.MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != hash {
		return nil, fmt.Errorf("archive checksum mismatch")
	}
	return b, nil
}

func (o Objects) Ready(ctx context.Context) error {
	res, e := o.request(ctx, "HEAD", "", nil)
	if e != nil {
		return e
	}
	return res.Body.Close()
}
