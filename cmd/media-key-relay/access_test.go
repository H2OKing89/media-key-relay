//go:build !windows

package main

import (
	"os"
	"testing"
)

// setAccess gives path the access that mode describes.
func setAccess(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}
