package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecutableFlows(t *testing.T) {
	t.Run("setup EOF without config", func(t *testing.T) {
		c := newChild(t, "cached", false)
		check(c, t)
		c.finish(t, true)
		c.assertCalls(t, "")
	})
	t.Run("cached", func(t *testing.T) {
		c := newChild(t, "cached", true)
		check(c, t)
		r := c.exchange(t, startLine())
		if r["message"] != "cached_keys" {
			t.Fatal(r)
		}
		assertKeys(t, r)
		c.finish(t, true)
		c.assertCalls(t, "/get-request\n")
	})
	t.Run("fresh", func(t *testing.T) {
		c := newChild(t, "fresh", true)
		check(c, t)
		r := c.exchange(t, startLine())
		if r["message"] != "license_request" {
			t.Fatal(r)
		}
		if r["data"].(map[string]any)["challenge_b64"] != "Y2hhbGxlbmdl" {
			t.Fatal("incorrect challenge")
		}
		r = c.exchange(t, `{"version":1,"message":"license_response","data":{"license_b64":"bGljZW5zZQ=="}}`)
		if r["message"] != "keys" {
			t.Fatal(r)
		}
		assertKeys(t, r)
		c.finish(t, true)
		c.assertCalls(t, "/get-request\n/decrypt-response\n")
	})
	for _, tc := range []struct {
		name, scenario string
		config         bool
		configMode     os.FileMode // applied to the config file when nonzero
		code, calls    string
	}{
		{"oversized output", "large", true, 0, "invalid_provider_response", "/get-request\n"},
		{"malformed provider response", "malformed", true, 0, "invalid_provider_response", "/get-request\n"},
		{"insecure config", "cached", true, 0644, "helper_configuration_error", ""},
		{"missing config", "cached", false, 0, "helper_configuration_error", ""},
		{"provider unavailable has no retry", "unavailable", true, 0, "provider_unavailable", "/get-request\n"},
		{"provider rejection", "reject", true, 0, "provider_rejected", "/get-request\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newChild(t, tc.scenario, tc.config)
			if tc.configMode != 0 {
				if err := os.Chmod(filepath.Join(filepath.Dir(c.calls), "config.json"), tc.configMode); err != nil {
					t.Fatal(err)
				}
			}
			check(c, t)
			r := c.exchange(t, startLine())
			if r["error_code"] != tc.code {
				t.Fatalf("expected %s, got %v", tc.code, r)
			}
			c.finish(t, false)
			c.assertCalls(t, tc.calls)
		})
	}
	for _, s := range []string{`{}`, `{"version":1,"message":"check","data":{"api":"other"}}`, `{"version":1,"version":1,"message":"check","data":{"api":"widevine"}}`} {
		t.Run("malformed "+s, func(t *testing.T) {
			c := newChild(t, "cached", true)
			r := c.exchange(t, s)
			if r["error_code"] != "invalid_request" {
				t.Fatal(r)
			}
			c.finish(t, false)
			c.assertCalls(t, "")
		})
	}
	t.Run("bridge cancels with EOF while response is pending", func(t *testing.T) {
		c := newChild(t, "fresh", true)
		check(c, t)
		r := c.exchange(t, startLine())
		if r["message"] != "license_request" {
			t.Fatal(r)
		}
		// Clean shutdown: exit 0, no further output, no decrypt-response call.
		c.finish(t, true)
		c.assertCalls(t, "/get-request\n")
	})
	t.Run("invalid PSSH before config", func(t *testing.T) {
		c := newChild(t, "cached", false)
		check(c, t)
		r := c.exchange(t, `{"version":1,"message":"widevine_start","data":{"asin":"SYNTHETIC","pssh_b64":"YQ=="}}`)
		if r["error_code"] != "invalid_request" {
			t.Fatal(r)
		}
		c.finish(t, false)
		c.assertCalls(t, "")
	})
	t.Run("invalid response", func(t *testing.T) {
		c := newChild(t, "fresh", true)
		check(c, t)
		c.exchange(t, startLine())
		r := c.exchange(t, `{"version":1,"message":"license_response","data":{"license_b64":"bGlj\nZW5zZQ=="}}`)
		if r["error_code"] != "invalid_request" {
			t.Fatal(r)
		}
		c.finish(t, false)
		c.assertCalls(t, "/get-request\n")
	})
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestBoundedAndBrokenTransport(t *testing.T) {
	check := `{"version":1,"message":"check","data":{"api":"widevine"}}` + "\n"
	if run(strings.NewReader(check), failWriter{}) == 0 {
		t.Fatal("broken stdout reported success")
	}
	for _, input := range []string{strings.Repeat(" ", 1<<20) + "\n", `{"version":1,"message":"check","data":{"api":"widevine"}}`, `{"version":1,"Message":"check","data":{"api":"widevine"}}` + "\n", `{"version":1,"message":"check","data":{"api":"widevine","x":"\ud800"}}` + "\n"} {
		var out strings.Builder
		if run(strings.NewReader(input), &out) == 0 {
			t.Fatal("invalid frame reported success")
		}
		if out.Len() > 1024 || !strings.Contains(out.String(), `"error_code":"invalid_request"`) {
			t.Fatalf("invalid error frame %q", out.String())
		}
	}
}
