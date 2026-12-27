//go:build !linux

package main

import "os"

// Diagnostics are implemented on Linux only, where descriptor-relative safe
// creation exists. Elsewhere they fail closed: with them enabled, the relay
// refuses the session.
func createDiagnosticFile(string) (*os.File, error) { return nil, errDiagnostics }
