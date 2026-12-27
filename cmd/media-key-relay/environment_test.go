package main

import (
	"os"
	"testing"
)

// Relay children are given what they need explicitly. No other test may
// inherit a developer's own configuration or diagnostics directory.
func TestMain(m *testing.M) {
	if os.Getenv("HELPER_TEST_PROCESS") == "" && os.Getenv("DIAG_TEST_PROCESS") == "" {
		_ = os.Unsetenv("WIDEVINE_HELPER_CONFIG")
		_ = os.Unsetenv(diagnosticsEnv)
	}
	os.Exit(m.Run())
}
