package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenConfigWindows(t *testing.T) {
	write := func(t *testing.T) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, []byte("synthetic"), 0600); err != nil {
			t.Fatal(err)
		}
		setAccess(t, path, 0600)
		return path
	}
	t.Run("private file", func(t *testing.T) {
		f, err := openConfig(write(t))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		if b, err := io.ReadAll(f); err != nil || string(b) != "synthetic" {
			t.Fatalf("read %q, %v", b, err)
		}
	})
	// Everyone, Users and Authenticated Users; reading or only changing.
	for name, entry := range map[string]string{
		"everyone reads":             "*S-1-1-0:(R)",
		"users write":                "*S-1-5-32-545:(W)",
		"authenticated users delete": "*S-1-5-11:(D)",
	} {
		t.Run(name, func(t *testing.T) {
			path := write(t)
			grant(t, path, entry)
			f, err := openConfig(path)
			if err == nil {
				_ = f.Close()
			}
			if !errors.Is(err, errNotPrivate) {
				t.Fatalf("got %v, want errNotPrivate", err)
			}
		})
	}
	t.Run("directory", func(t *testing.T) {
		if f, err := openConfig(t.TempDir()); err == nil {
			_ = f.Close()
			t.Fatal("directory accepted")
		}
	})
}
