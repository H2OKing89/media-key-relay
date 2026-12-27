package decryptlabs

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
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
		name               string
		status, size, want int
		readErr            error // returned after size bytes instead of EOF
		result             error
	}{
		{"small", http.StatusForbidden, 512, 512, nil, ErrRejected},
		{"at the bound", http.StatusForbidden, maxResponseBytes, maxResponseBytes, nil, ErrRejected},
		{"over the bound", http.StatusForbidden, maxResponseBytes + 4096, maxResponseBytes, nil, ErrRejected},
		{"read error", http.StatusForbidden, 512, 512, io.ErrUnexpectedEOF, ErrRejected},
		{"switching protocols", http.StatusSwitchingProtocols, 512, 0, nil, ErrUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var content io.Reader = strings.NewReader(strings.Repeat("x", tc.size))
			if tc.readErr != nil {
				content = io.MultiReader(content, iotest.ErrReader(tc.readErr))
			}
			body := &trackedBody{r: content}
			a, err := New(Config{APIKey: "synthetic", Scheme: "ChromeCDM"}, roundTrip(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tc.status, Body: body, Header: make(http.Header)}, nil
			}))
			if err != nil {
				t.Fatal(err)
			}
			var out struct{}
			if err := a.post(context.Background(), "/get-request", struct{}{}, &out); err != tc.result {
				t.Fatalf("post error %v, want %v", err, tc.result)
			}
			if body.read != tc.want || !body.closed {
				t.Fatalf("read %d bytes (want %d), closed %t", body.read, tc.want, body.closed)
			}
		})
	}
}
