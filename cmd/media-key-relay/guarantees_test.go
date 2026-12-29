package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/H2OKing89/media-key-relay/internal/provider"
)

// Each message is otherwise valid, so only the version or message name can be
// what gets it refused.
func TestVersionAndMessageNameAreRequired(t *testing.T) {
	if !configSupported {
		t.Skip("no configuration support on this platform")
	}
	cfg := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(cfg, []byte(`{"api_key":"synthetic-credential","scheme":"ChromeCDM","service_certificate_b64":"Y2VydA=="}`), 0600); err != nil {
		t.Fatal(err)
	}
	setAccess(t, cfg, 0600)
	t.Setenv("WIDEVINE_HELPER_CONFIG", cfg)
	valid := []string{`{"version":1,"message":"check","data":{"api":"widevine"}}`, startLine(),
		`{"version":1,"message":"license_response","data":{"license_b64":"bGljZW5zZQ=="}}`}
	names := []string{"check", "widevine_start", "license_response"}
	refusals := []*problem{problemCheck, problemStart, problemLicense}
	for stage, name := range names {
		for _, change := range [][2]string{{`"version":1`, `"version":2`}, {`"message":"` + name + `"`, `"message":"bogus"`}} {
			t.Run(name+" with "+change[1], func(t *testing.T) {
				lines := append([]string(nil), valid[:stage+1]...)
				lines[stage] = strings.Replace(lines[stage], change[0], change[1], 1)
				calls := 0
				fake := roundTripFunc(func(*http.Request) (*http.Response, error) {
					calls++
					body := `{"message":"success","message_type":"license-request","challenge":"Y2hhbGxlbmdl","session_id":"synthetic-session"}`
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
				})
				var out strings.Builder
				status := runSession(context.Background(), strings.NewReader(strings.Join(lines, "\n")+"\n"), &out, options{supported: true, providerTransport: fake})
				replies := strings.Split(strings.TrimSpace(out.String()), "\n")
				if status != 1 || replies[len(replies)-1] != `{"version":1,"message":"error","error_code":"invalid_request","error":"`+refusals[stage].message()+`"}` {
					t.Fatalf("status %d, output %q", status, out.String())
				}
				// Only the license stage comes after a provider call.
				if want := stage / 2; calls != want {
					t.Fatalf("provider calls %d, want %d", calls, want)
				}
			})
		}
	}
}

func TestKeysMustBeSixteenBytes(t *testing.T) {
	const full, short = "AAAAAAAAAAAAAAAAAAAAAQ==", "AAE="
	if !validKeys([]provider.Key{{KIDB64: full, KeyB64: full}}) {
		t.Fatal("16-byte pair refused")
	}
	for _, k := range []provider.Key{{KIDB64: short, KeyB64: full}, {KIDB64: full, KeyB64: short}} {
		if validKeys([]provider.Key{k}) {
			t.Fatalf("short value accepted: %+v", k)
		}
	}
}
