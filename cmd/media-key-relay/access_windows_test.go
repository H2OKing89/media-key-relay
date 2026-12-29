package main

import (
	"os"
	"os/exec"
	"testing"
)

// setAccess gives path the access that mode describes. Temporary folders can
// carry entries for other accounts, so inherited access is removed first;
// group or other bits then add Everyone.
func setAccess(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	user, err := currentUserSID()
	if err != nil {
		t.Fatal(err)
	}
	icacls(t, path, "/inheritance:r", "/grant:r", "*"+user+":F")
	if mode&0077 != 0 {
		grant(t, path, "*S-1-1-0:(R)")
	}
}

func grant(t *testing.T, path, entry string) {
	t.Helper()
	icacls(t, path, "/grant", entry)
}

func icacls(t *testing.T, path string, args ...string) {
	t.Helper()
	if out, err := exec.Command("icacls", append([]string{path}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("icacls: %v: %s", err, out)
	}
}
