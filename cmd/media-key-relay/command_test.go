package main

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestCommand(t *testing.T) {
	t.Setenv(configEnv, "")
	for _, tc := range []struct {
		args           []string
		status         int
		stdout, stderr string
	}{
		{[]string{"--help"}, 0, "check-config", ""},
		{[]string{"-h"}, 0, "check-config", ""},
		{[]string{"--version"}, 0, "Widevine helper contract 1", ""},
		{[]string{"check-confg"}, 2, "", "Commands you can run"},
		{[]string{"--version", "extra"}, 2, "", "Commands you can run"},
		{[]string{"check-config", "one", "two"}, 2, "", "Commands you can run"},
		{[]string{"check-config", "--help"}, 2, "", "Commands you can run"},
	} {
		var out, errOut strings.Builder
		status := command(tc.args, &out, &errOut)
		if status != tc.status || !contains(out.String(), tc.stdout) || !contains(errOut.String(), tc.stderr) {
			t.Errorf("%q: status %d, stdout %q, stderr %q", tc.args, status, out.String(), errOut.String())
		}
	}
	if configSupported {
		var out, errOut strings.Builder
		if status := command([]string{"check-config"}, &out, &errOut); status != 2 || out.Len() != 0 || !strings.Contains(errOut.String(), "Name the config file") {
			t.Errorf("no file: status %d, stderr %q", status, errOut.String())
		}
	}
}

// contains treats an empty want as "nothing written".
func contains(got, want string) bool {
	if want == "" {
		return got == ""
	}
	return strings.Contains(got, want)
}

func TestVersion(t *testing.T) {
	released := &debug.BuildInfo{Main: debug.Module{Version: "v0.1.0-alpha.4"}}
	for info, want := range map[*debug.BuildInfo]string{nil: "(devel)", {}: "(devel)", released: "v0.1.0-alpha.4"} {
		if got := version(info); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
