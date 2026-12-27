package main

import (
	"context"
	"io"
	"os"
)

func main() {
	// audible-rs starts the relay without arguments; they are only for people.
	if len(os.Args) > 1 {
		os.Exit(command(os.Args[1:], os.Stdout, os.Stderr))
	}
	os.Exit(run(os.Stdin, os.Stdout))
}

func run(in io.Reader, out io.Writer) int {
	return runSession(context.Background(), in, out, options{supported: configSupported})
}
