package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
)

const usage = `media-key-relay is run by audible-rs, not by hand.

Commands you can run yourself:
  media-key-relay check-config [FILE]   check your config file, without contacting the provider
  media-key-relay --version             show the version
  media-key-relay --help                show this help

check-config reads FILE, or the file named in WIDEVINE_HELPER_CONFIG.

Setup guide:
  https://gitlab.qking.dev/H2OKing/media-key-relay/-/blob/main/docs/getting-started.md
`

// command handles a run with arguments and returns the exit status: 0 on
// success, 1 when check-config finds a problem and 2 when the arguments are
// unknown or check-config has no file to check.
// It never reads standard input.
func command(args []string, out, errOut io.Writer) int {
	switch {
	case len(args) == 1 && (args[0] == "--help" || args[0] == "-h"):
		_, _ = io.WriteString(out, usage)
		return 0
	case len(args) == 1 && args[0] == "--version":
		info, _ := debug.ReadBuildInfo()
		_, _ = fmt.Fprintf(out, "media-key-relay %s (Widevine helper contract 1)\n", version(info))
		return 0
	// A FILE starting with "-" is a mistyped option; ./-name still works.
	case args[0] == "check-config" && (len(args) == 1 || len(args) == 2 && !strings.HasPrefix(args[1], "-")):
		path := os.Getenv(configEnv)
		if len(args) == 2 {
			path = args[1]
		}
		return checkConfig(path, out, errOut)
	default:
		_, _ = io.WriteString(errOut, usage)
		return 2
	}
}

// version is the module version Go stamps into the binary: the release tag for
// a release build.
func version(info *debug.BuildInfo) string {
	if info == nil || info.Main.Version == "" {
		return "(devel)"
	}
	return info.Main.Version
}

// checkConfig applies the checks a download applies to the configuration. It
// prints which one failed, never a value from the file.
func checkConfig(path string, out, errOut io.Writer) int {
	var p *problem
	switch {
	case !configSupported:
		p = problemPlatform
	case path == "":
		_, _ = io.WriteString(errOut, "Name the config file: media-key-relay check-config FILE\n")
		return 2
	default:
		_, p = newAdapter(path, nil)
	}
	if p != nil {
		_, _ = fmt.Fprintf(errOut, "Problem: %s\n", p.text)
		return 1
	}
	_, _ = io.WriteString(out, "The config file looks valid. The provider was not contacted, so the API key has not been tested.\n")
	return 0
}
