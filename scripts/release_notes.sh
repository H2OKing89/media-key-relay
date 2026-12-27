#!/bin/sh
# Print the release notes for a tag: a fixed introduction, then the tag's own
# section of CHANGELOG.md. Fail when there is no such section.
set -eu
tag=${1:?usage: release_notes.sh TAG}
version=${tag#v}
section=$(awk -v want="## $version" '
    $0 == want { found = 1; next }
    /^## / { found = 0 }
    found && (NF || printed) { print; printed = 1 }
' CHANGELOG.md)
if [ -z "$section" ]; then
    echo "CHANGELOG.md has no notes under '## $version'." >&2
    exit 1
fi
cat <<'INTRO'
Early alpha. Widevine helper contract 1.

**Which file do I need?** Run `uname -sm` to see your system.

| Your computer | File |
| --- | --- |
| Linux, Intel or AMD (`x86_64`) | `media-key-relay-linux-amd64` |
| Linux, 64-bit ARM (`aarch64`), not tested on ARM hardware | `media-key-relay-linux-arm64` |
| Mac, Intel or Apple silicon, never tested on a Mac | `media-key-relay-darwin-amd64` or `-arm64` |

Windows is not supported. You also need [audible-rs](https://github.com/mkb79/audible-rs) and a Decrypt Labs API key.

This is not a program you double-click. Follow the [Linux setup guide](https://gitlab.qking.dev/H2OKing/media-key-relay/-/blob/main/docs/getting-started.md), which also checks that your download is genuine (see also `docs/gitlab-release.md`). The guide follows the newest code: before you start, check that the version it downloads matches this release page.

INTRO
printf '%s\n' "$section"
