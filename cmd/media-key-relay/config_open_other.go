//go:build !unix && !windows

package main

import (
	"errors"
	"os"
)

// configSupported is false where there is no tested way to tell that the file
// is private to its owner. The relay fails closed until an equivalent safe
// opener is implemented and tested.
const configSupported = false

const modeBitsArePermissions = false

func openConfig(string) (*os.File, error) {
	return nil, errors.New("configuration unsupported on this platform")
}
