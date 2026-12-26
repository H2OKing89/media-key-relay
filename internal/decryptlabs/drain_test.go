package decryptlabs

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type trackedBody struct {
	r      io.Reader
	read   int
	closed bool
}

func (b *trackedBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	b.read += n
	return n, err
}
func (b *trackedBody) Close() error { b.closed = true; return nil }

func TestNonOKBodyIsDrainedWithinBound(t *testing.T) {
	for _, tc := range []struct {
		name       string
		size, want int
	}{
		{"small", 512, 512},
		{"at the bound", maxResponseBytes, maxResponseBytes},
		{"over the bound", maxResponseBytes + 4096, maxResponseBytes},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := &trackedBody{r: strings.NewReader(strings.Repeat("x", tc.size))}
			a, err := New(Config{APIKey: "synthetic", Scheme: "ChromeCDM"}, roundTrip(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusForbidden, Body: body, Header: make(http.Header)}, nil
			}))
			if err != nil {
				t.Fatal(err)
			}
			var out struct{}
			if err := a.post(context.Background(), "/get-request", struct{}{}, &out); err != ErrRejected {
				t.Fatalf("post error %v, want %v", err, ErrRejected)
			}
			if body.read != tc.want || !body.closed {
				t.Fatalf("read %d bytes (want %d), closed %t", body.read, tc.want, body.closed)
			}
		})
	}
}
