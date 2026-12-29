# Media Key Relay

Media Key Relay is a small program that works with [audible-rs](https://github.com/mkb79/audible-rs) to obtain Widevine license keys through a Decrypt Labs account. audible-rs runs the relay when it needs it (audible-rs calls this kind of program a *Widevine helper*); this is not a standalone app or a replacement for Audible.

The project was previously called **Widevine License Helper**. `v0.1.0-alpha.1` and `v0.1.0-alpha.2` were published under that name, so their download files are named `widevine-license-helper-*`. If you set one up, see [Moving from the old name](docs/getting-started.md#moving-from-the-old-name).

**Current release: [v0.1.0-alpha.4](https://gitlab.qking.dev/H2OKing/media-key-relay/-/releases/v0.1.0-alpha.4).** This is an early test release. The published Linux x86_64 file has completed one download with a development build of audible-rs, five commits after v0.1.0-alpha.13. A build of the same code, made before release, also completed a fresh license exchange and a Dolby Atmos download using keys the provider already held. The released alpha.13 tag itself has only been checked offline. ARM and macOS files have not been run. See [test evidence](docs/test-evidence.md) for details.

## Start here

1. Read the [beginner's Linux setup guide](docs/getting-started.md). It explains how to download and verify the relay, create its private configuration, and connect it to audible-rs.
2. If something goes wrong, use [troubleshooting](docs/troubleshooting.md).

You need Linux on a 64-bit Intel/AMD or ARM computer, a compatible audible-rs installation with an Android-registered Audible account, and a Decrypt Labs API key and provider settings. You do **not** need to install Go to use a downloaded release. The ARM Linux binary is cross-compiled; no ARM runtime test is recorded. macOS binaries are provided but have not been run on a Mac. No Windows download is published. A build from source loads its config file on Windows only if no one but you, SYSTEM and Administrators can access it; it has had limited testing.

The setup uses a terminal and a private configuration file. The relay does not receive your Audible login; audible-rs does not receive your provider API key. Keep provider credentials, certificates, content keys and diagnostic files private.

## More information

- [Troubleshooting](docs/troubleshooting.md) and [optional diagnostics](docs/diagnostics.md)
- [Release downloads](https://gitlab.qking.dev/H2OKing/media-key-relay/-/releases), [release verification](docs/gitlab-release.md), and [changelog](CHANGELOG.md)
- [Build from source and development](docs/development.md), [protocol reference](docs/protocol.md), [design](docs/design.md), and [provider adapter notes](internal/provider/README.md)
- [Contributing](CONTRIBUTING.md) and [private vulnerability reporting](SECURITY.md)

The canonical repository is on [GitLab](https://gitlab.qking.dev/H2OKing/media-key-relay); [GitHub](https://github.com/H2OKing89/media-key-relay) is a mirror. This independent project is not affiliated with Audible or Decrypt Labs. Licensed under [MIT](LICENSE).
