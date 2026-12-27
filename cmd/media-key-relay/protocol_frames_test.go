package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestLargeIndependentFrames(t *testing.T) {
	c := newChild(t, "fresh_big", true)
	check(c, t)
	box := psshBox(make([]byte, 550006))
	start := fmt.Sprintf(`{"version":1,"message":"widevine_start","data":{"asin":"synthetic","pssh_b64":%q}}`, base64.StdEncoding.EncodeToString(box))
	if len(start)+1 != 733467 {
		t.Fatalf("start frame length=%d", len(start)+1)
	}
	r := c.exchange(t, start)
	if r["message"] != "license_request" {
		t.Fatalf("start: %v", r)
	}
	license := base64.StdEncoding.EncodeToString(make([]byte, 250000))
	b, _ := json.Marshal(map[string]any{"version": 1, "message": "license_response", "data": map[string]string{"license_b64": license}})
	b = append(b, []byte(strings.Repeat(" ", 6))...)
	if len(b)+1 != 333411 {
		t.Fatalf("response frame length=%d", len(b)+1)
	}
	r = c.exchange(t, string(b))
	if r["message"] != "keys" {
		t.Fatalf("finish failed for legal frames: %v", r)
	}
	assertKeys(t, r)
	c.finish(t, true)
	c.assertCalls(t, "/get-request\n/decrypt-response\n")
}
