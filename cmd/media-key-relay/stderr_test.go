package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// GODEBUG is read once per process, so the session runs in a child. The child
// can dial only its own loopback HTTP/2 server.
func TestProviderDebugLoggingStaysOffStderr(t *testing.T) {
	if !configSupported {
		t.Skip("no configuration support on this platform")
	}
	if os.Getenv("STDERR_TEST_CHILD") == "1" {
		sessionOverHTTP2(t)
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestProviderDebugLoggingStaysOffStderr$")
	cmd.Env = append(os.Environ(), "STDERR_TEST_CHILD=1", "GODEBUG=http2debug=2")
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("child: %v %s", err, stdout.String())
	}
	for _, leak := range []string{"http2:", "synthetic-credential", "00000000000000000000000000000002"} {
		if strings.Contains(stderr.String(), leak) {
			t.Fatalf("stderr contains %q", leak)
		}
	}
}

func sessionOverHTTP2(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 2 {
			w.WriteHeader(http.StatusHTTPVersionNotSupported)
			return
		}
		_, _ = io.Copy(io.Discard, r.Body)
		body := `{"message":"success","message_type":"cached-keys","cached_keys":"00000000000000000000000000000001:00000000000000000000000000000002"}`
		_, _ = io.WriteString(w, body)
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	transport := server.Client().Transport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.TLSClientConfig.ServerName = "example.com" // a name in the test certificate
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	cfg := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(cfg, []byte(`{"api_key":"synthetic-credential","scheme":"ChromeCDM","service_certificate_b64":"Y2VydA=="}`), 0600); err != nil {
		t.Fatal(err)
	}
	setAccess(t, cfg, 0600)
	t.Setenv("WIDEVINE_HELPER_CONFIG", cfg)
	input := `{"version":1,"message":"check","data":{"api":"widevine"}}` + "\n" + startLine() + "\n"
	var out strings.Builder
	if status := runSession(context.Background(), strings.NewReader(input), &out, options{supported: true, providerTransport: transport}); status != 0 || !strings.Contains(out.String(), "cached_keys") {
		t.Fatalf("status %d, output %q", status, out.String())
	}
}
