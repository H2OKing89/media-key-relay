package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCancelledContextStopsProviderCall(t *testing.T) {
	if !configSupported {
		t.Skip("no configuration support on this platform")
	}
	cfg := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(cfg, []byte(`{"api_key":"synthetic-credential","scheme":"ChromeCDM","service":"synthetic","service_certificate_b64":"Y2VydA=="}`), 0600); err != nil {
		t.Fatal(err)
	}
	setAccess(t, cfg, 0600)
	t.Setenv("WIDEVINE_HELPER_CONFIG", cfg)
	input := `{"version":1,"message":"check","data":{"api":"widevine"}}` + "\n" + startLine() + "\n" +
		`{"version":1,"message":"license_response","data":{"license_b64":"bGljZW5zZQ=="}}` + "\n"

	for _, tc := range []struct {
		name          string
		cancelOn      int
		providerFails bool
		stage         string
	}{
		{"get-request", 1, true, diagStageGetRequest},
		{"get-request that still succeeds", 1, false, diagStageGetRequest},
		{"decrypt-response", 2, true, diagStageDecrypt},
		{"decrypt-response that still succeeds", 2, false, diagStageDecrypt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			provider := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls == tc.cancelOn {
					cancel()
					if tc.providerFails {
						<-r.Context().Done()
						return nil, r.Context().Err()
					}
				}
				body := `{"message":"success","message_type":"license-request","challenge":"Y2hhbGxlbmdl","session_id":"synthetic-session"}`
				if calls == 2 {
					body = `{"message":"success","keys":"00000000000000000000000000000001:00000000000000000000000000000002"}`
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
			})
			var out, log bytes.Buffer
			status := runSession(ctx, strings.NewReader(input), &out, options{
				supported:         true,
				providerTransport: provider,
				openDiagnostics:   func(string) (*diagSink, error) { return newDiagSink(&log, nil), nil },
			})
			lines := strings.Split(strings.TrimSpace(out.String()), "\n")
			if status != 1 || lines[len(lines)-1] != `{"version":1,"message":"error","error_code":"provider_unavailable","error":"the provider call was interrupted (provider_unavailable)"}` {
				t.Fatalf("status %d, output %q", status, out.String())
			}
			// check_ok, the license request before a second call, then the error.
			if calls != tc.cancelOn || len(lines) != tc.cancelOn+1 {
				t.Fatalf("calls %d, output %q", calls, out.String())
			}
			want := `"event":"session_end","outcome":"cancelled","error":"provider_unavailable","stage":"` + tc.stage + `"`
			if !strings.Contains(log.String(), want) {
				t.Fatalf("diagnostics lack %s: %s", want, log.String())
			}
		})
	}
}
