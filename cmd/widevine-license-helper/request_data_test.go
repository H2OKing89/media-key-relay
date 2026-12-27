package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/H2OKing89/widevine-license-helper/internal/transport"
)

// read is tested directly because each stage also rejects non-object data
// itself, so a whole-session test would pass without the check in read.
func TestReadRequiresObjectData(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        error
	}{
		{"object", `{"version":1,"message":"check","data":{}}`, nil},
		{"object after whitespace", "{\"version\":1,\"message\":\"check\",\"data\": \t\r {} }", nil},
		{"missing", `{"version":1,"message":"check"}`, transport.ErrInvalid},
		{"null", `{"version":1,"message":"check","data":null}`, transport.ErrInvalid},
		{"array", `{"version":1,"message":"check","data":[]}`, transport.ErrInvalid},
		{"string", `{"version":1,"message":"check","data":"{}"}`, transport.ErrInvalid},
		{"number", `{"version":1,"message":"check","data":1}`, transport.ErrInvalid},
		{"boolean", `{"version":1,"message":"check","data":true}`, transport.ErrInvalid},
		{"whitespace only", `{"version":1,"message":"check","data":   }`, transport.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &session{reader: transport.NewReader(strings.NewReader(tc.input + "\n"))}
			if _, err := s.read(); !errors.Is(err, tc.want) {
				t.Fatalf("read error %v, want %v", err, tc.want)
			}
		})
	}
}
