package provider

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const licenseRequest = `{"message":"success","message_type":"license-request","challenge":"Y2hhbGxlbmdl","session_id":"session"}`

// The production transport must refuse a certificate it does not trust. The
// dialer reaches only the local server.
func TestUntrustedCertificateIsRefused(t *testing.T) {
	requests := 0
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests++ }))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	a, err := New(Config{APIKey: "synthetic", Scheme: "ChromeCDM"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	transport := a.client.Transport.(*http.Transport)
	transport.Proxy = nil
	// Use a name the test certificate carries, so that its untrusted issuer is
	// the only reason left to refuse it.
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	}
	transport.TLSClientConfig.ServerName = "example.com"
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	_, err = a.Start(context.Background(), pssh)
	server.Close() // waits for the handler before requests is read
	if !errors.Is(err, ErrUnavailable) || requests != 0 {
		t.Fatalf("error %v, requests %d", err, requests)
	}
}

// A replayable body lets the HTTP client send a request a second time.
func TestProviderRequestCannotBeReplayed(t *testing.T) {
	calls := 0
	a, err := New(Config{APIKey: "synthetic", Scheme: "ChromeCDM"}, roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.GetBody != nil {
			t.Error("request body can be replayed")
		}
		return response(http.StatusOK, licenseRequest), nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.Start(context.Background(), pssh); err != nil || calls != 1 {
		t.Fatalf("error %v, calls %d", err, calls)
	}
}

type countingReader struct {
	r    io.Reader
	read int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.read += n
	return n, err
}

// Trailing spaces keep the reply valid JSON, so only the size can refuse it.
func TestOversizedProviderReply(t *testing.T) {
	body := &countingReader{r: strings.NewReader(licenseRequest + strings.Repeat(" ", 2*maxResponseBytes))}
	a, err := New(Config{APIKey: "synthetic", Scheme: "ChromeCDM"}, roundTrip(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(body), Header: make(http.Header)}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.Start(context.Background(), pssh); !errors.Is(err, ErrResponse) || body.read > maxResponseBytes+1 {
		t.Fatalf("error %v, bytes read %d", err, body.read)
	}
}

func TestReplyMustSaySuccess(t *testing.T) {
	for _, message := range []string{`"message":"error",`, `"message":"pending",`, ``} {
		start, _ := fixture(t, `{`+message+`"message_type":"cached-keys","cached_keys":"`+kid+`:`+key+`"}`)
		if _, err := start.Start(context.Background(), pssh); !errors.Is(err, ErrResponse) {
			t.Errorf("get-request %q: %v", message, err)
		}
		finish, _ := fixture(t, licenseRequest, `{`+message+`"keys":"`+kid+`:`+key+`"}`)
		if _, err := finish.Start(context.Background(), pssh); err != nil {
			t.Fatal(err)
		}
		if _, err := finish.Finish(context.Background(), "bGljZW5zZQ=="); !errors.Is(err, ErrResponse) {
			t.Errorf("decrypt-response %q: %v", message, err)
		}
	}
}

func TestShortKeyValuesAreRefused(t *testing.T) {
	for _, pair := range []string{"0011:" + key, kid + ":0011"} {
		a, _ := fixture(t, `{"message":"success","message_type":"cached-keys","cached_keys":"`+pair+`"}`)
		if _, err := a.Start(context.Background(), pssh); !errors.Is(err, ErrResponse) {
			t.Errorf("%s: %v", pair, err)
		}
	}
}
