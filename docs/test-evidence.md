# Test evidence

The entries below, except those for `v0.1.0-alpha.3` and `v0.1.0-alpha.4`, were recorded before the project was renamed from Widevine License Helper to Media Key Relay; "helper" means this program.

Live and synthetic evidence are kept separate here. Neither alone establishes everything; the gaps are listed.

## Published alpha.4

GitLab built and published `v0.1.0-alpha.4` from commit
`e525da608fb4c901103b37a3c8d0070d15f628d7` in
[pipeline 1601](https://gitlab.qking.dev/H2OKing/media-key-relay/-/pipelines/1601).
All four binaries and the build metadata were downloaded anonymously with curl
and checked against the signed checksum list, and the signature was verified
with the project public key. The Linux amd64 binary records that commit with
`vcs.modified=false`.

On December 27, 2026 (UTC), that downloaded Linux amd64 binary was installed and
used with audible-rs `0.1.0-alpha.13+gb41076e` to download and decrypt one US
title with `--widevine --decrypt`. ffmpeg decoded the file completely without
errors. Diagnostics were off, so which provider branch ran was not recorded.

No ARM or macOS runtime test was made.

## Published alpha.2

GitLab built and published `v0.1.0-alpha.2` from commit
`5e38daebfca2782a767b463ed62173fe21c6704e` in
[pipeline 1428](https://gitlab.qking.dev/H2OKing/media-key-relay/-/pipelines/1428).
The first release build failed its clean-tree check because the Semgrep report
of an earlier job was downloaded into the checkout. That report was deleted and
the build retried on the same tag; the CI configuration has since been fixed.

All four published binaries and the build metadata were downloaded anonymously
with curl and checked against the signed checksum list, the signature was
verified with the project public key, and each binary records that commit with
`vcs.modified=false`. The Linux amd64 binary answered the setup `check`.

This release has had no live provider test, no test through a real proxy, no
session with audible-rs, and no ARM or macOS runtime test.

## Published alpha.1

GitLab built and published `v0.1.0-alpha.1` from commit
`5124bad29a791f7308bfd09f3e4d3c43a2efcfa8` in
[pipeline 193](https://gitlab.qking.dev/H2OKing/media-key-relay/-/pipelines/193).
Its checks passed, and all four published binaries and the build metadata were
downloaded and checked against the signed checksum list. The signature was
verified with the project public key. This verifies the release files against
that key; it is not independent build provenance, a live provider test, or a
macOS runtime test. Anonymous downloads worked with curl; a Python-urllib user
agent received HTTP 403 during the release check.

## Earlier live test

One live test used audible-rs commit `85778fc5a2de761970fe024ea9d1ed7f07df5498` and this helper at commit `a787dfe8138bc99bf0e4031f332385c67a95a78f`, which predates the optional diagnostics:

- An AAC download and a separate spatial-audio download both succeeded using the helper.
- MediaInfo identified the spatial output as Dolby Digital Plus with Dolby Atmos (E-AC-3 JOC). The audio played, and a full software decode completed without error-level diagnostics.

Limits of this evidence:

- **Provider path unknown for this test.** It was not recorded whether either download used provider-cached keys or a fresh license exchange. The later test below records the cache branch separately.
- **Media capture unverified.** A common strong validator across the contributing media responses was not established. Downloading media and validating byte ranges are audible-rs's job, not this helper's.
- **Not audible-rs's decryption.** The playable M4B was produced by a separate key-pipe remux tool, not by audible-rs's built-in decrypt path. That remux added no chapters or cover art.
- **Atmos rendering untested.** Immersive Dolby Atmos playback was not tested on an Atmos-capable receiver.
- The test doesn't verify the device security level or hardware attestation.

## Later live cached-key test

On December 8, 2026, audible-rs branch commit `9386a1e9e48931410365c742d366fec603fb5ee1` and helper commit `925a448c121612349ee2f0f331553b1d86c08da6` completed a live Widevine AAC encrypted download. Helper diagnostics recorded the provider's `cached_keys` branch and successful delivery to the caller. The request did not ask for cached keys, but the provider returned them anyway.

This was a branch build, **not** the Alpha 13 release. It did not exercise a fresh challenge/license exchange (see the [December 19 test](#live-fresh-license-exchange-and-decryption)), audible-rs's built-in decryption, playback, or Atmos rendering. The remote media source identity was not independently established. These results do not establish general provider compatibility or entitlement.

## Live fresh license exchange and decryption

On December 19, 2026, the published `v0.1.0-alpha.1` Linux amd64 binary (verified against the signed checksum list; built from commit `5124bad29a791f7308bfd09f3e4d3c43a2efcfa8`) and audible-rs `0.1.0-alpha.13+gb41076e`, a development build five commits after the `v0.1.0-alpha.13` tag, downloaded and decrypted a US title with `--widevine --decrypt`. The configuration used scheme `L1` with `get_cached_keys` set to `false`.

- Helper diagnostics recorded a complete session (sequence 1 to 10, ending in `session_end` with outcome `ok`): the provider's `challenge` branch, `license_request_sent`, `license_response_received`, a successful `decrypt_response` provider call, then `result_ready` and `result_sent`. The two provider calls took 289 ms and 175 ms; the session took 604 ms.
- audible-rs decrypted the 880 MB `.cenc` file with aaxclean-cli into an 827 MB `.m4b`. ffprobe reported one AAC stream with a duration of 104,195 seconds, matching the library's runtime, and a 60-second decode from one hour in completed without errors. The `.wvkey` sidecar was created with mode 600.

Limits: one title, one provider setup and one scheme. The audible-rs build was not the `v0.1.0-alpha.13` tag itself. The ffmpeg decrypt backend, a full decode, playback on other devices, chapters and cover art were not checked.

## Live tests before v0.1.0-alpha.3

On December 27, 2026 (UTC), a Linux amd64 build of the changes released as `v0.1.0-alpha.3`, made before they were committed, was used with audible-rs `0.1.0-alpha.13+gb41076e` to download and decrypt two US titles with `--widevine --spatial --decrypt`.

- Helper diagnostics recorded the provider's `cached_keys` branch both times, including once with `get_cached_keys` set to `false`; the setting for the other run was not recorded. No fresh license exchange ran.
- ffprobe reported E-AC-3 with Dolby Atmos in 6 channels. 60-second decodes from the start, middle and end of each file completed without errors.

Limits: two titles and one provider setup. The published `v0.1.0-alpha.3` files were not run against the provider, and Atmos playback on a receiver was not checked.

## Live tests before v0.1.0-alpha.4

On December 27, 2026 (UTC), a Linux amd64 build of commit `3c0f01ef2a886439dbcd647f044347f11778ef4f` was used with audible-rs `0.1.0-alpha.13+gb41076e`.

- With the registered configuration path pointing at a file that does not exist, audible-rs showed the relay's sentence: `the Widevine helper failed: the config file was not found; check its path and file name (helper_configuration_error)`.
- One US title downloaded and decrypted with `--widevine --decrypt`. Helper diagnostics recorded the `challenge` branch: both provider calls succeeded and keys were delivered. ffprobe reported stereo AAC.
- One US title downloaded and decrypted with `--widevine --spatial --decrypt`. Diagnostics recorded the `cached_keys` branch. ffprobe reported E-AC-3 with Dolby Atmos in 6 channels.
- ffmpeg decoded both files completely without errors.

Limits: two titles and one provider setup. These tests ran before the release was built (see [Published alpha.4](#published-alpha4) for the published file), and Atmos playback on a receiver was not checked.

## Alpha 13 setup check

audible-rs `v0.1.0-alpha.13` and a helper built from commit `41d44c7a3130a23eab84d01c0b55a56706c48fe6` passed an offline setup handshake. A separate network-isolated synthetic start reached the provider call and failed as expected because networking was unavailable, rather than because the helper configuration was rejected. No live provider request or media download was made in this Alpha 13 check.

## Synthetic tests

- **This repository:** subprocess tests run the session with an in-memory fake
  provider and generated values. A separate production-binary test exercises
  the real entry point through setup and configuration failure without a live
  provider. This includes the diagnostics tests described in
  [development.md](development.md).
- **Cross-process with audible-rs:** a private harness, not part of either repository, runs 23 cross-process tests: audible-rs `85778fc` against a Go test build of this helper, with a loopback stand-in for Audible and an in-memory provider. It passed 23 of 23 with the helper at `a787dfe`. With the optional diagnostics change applied, it passed 23 of 23 again, both with diagnostics off and with diagnostics enabled.
  - In the enabled run, `WIDEVINE_HELPER_DIAGNOSTICS_DIR` was set only in the test process environment. It reached the helper through audible-rs's bridge and its `sh -c` launch.
  - Each of the 17 helper processes wrote one schema-valid file, and 16 were complete.
  - The exception was the simulated Audible denial: the bridge stopped that helper after `license_request_sent`.
  - In the successful sessions the bridge waited for the helper to exit normally, so `result_sent` and `session_end` were recorded.

  See the [design notes](design.md) for the earlier 19-test version.
