//go:build !unix

package main

import (
	"errors"
	"os"
)

// WINDOWS TEST BUILD ONLY - not for release. This does not check that the file
// is private to its owner (no ACL check).
const configSupported = true

func openConfig(path string) (*os.File, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("configuration must be a regular file")
	}
	return os.Open(path)
}
