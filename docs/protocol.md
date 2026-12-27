# Protocol reference

Each message is one UTF-8 JSON object per line, at most 1 MiB including the newline. Requests and successful responses have the form `{"version":1,"message":"...","data":{...}}`. An error from the relay has no `data`; it is `{"version":1,"message":"error","error_code":"...","error":"..."}` (see [Errors](#errors)). Binary values are standard padded base64.

A session with a fresh license exchange looks like this (`→` is audible-rs to relay, `←` is relay to audible-rs):

```text
→ {"version":1,"message":"check","data":{"api":"widevine"}}
← {"version":1,"message":"check_ok","data":{"api":"widevine","capabilities":["cache"],"contract":1}}
→ {"version":1,"message":"widevine_start","data":{"asin":"<ASIN>","pssh_b64":"<complete PSSH box>"}}
← {"version":1,"message":"license_request","data":{"challenge_b64":"<challenge>"}}
→ {"version":1,"message":"license_response","data":{"license_b64":"<Audible license response>"}}
← {"version":1,"message":"keys","data":{"keys":[{"kid_b64":"<KID>","key_b64":"<key>"}]}}
```

- **Setup only:** if stdin closes after `check_ok`, the relay exits successfully.
- **Cache hit:** the relay answers `widevine_start` with `cached_keys` (same `keys` shape) and the session ends there.
- **One session per process.** Start a new process for each title.
- `pssh_b64` must be a complete Widevine PSSH box (version 0 or 1), not just its inner initialization data.
- The relay validates every returned KID and key (16 bytes each) but does not check them against the selected track. That is audible-rs's job. If cached keys don't include the track's KID, the relay can't force a fresh exchange.

## Running it yourself

audible-rs starts the relay with no arguments. For people, the releases after `v0.1.0-alpha.3` also accept:

- `check-config [FILE]`: apply the checks a download applies to the configuration file (`FILE`, or the one named by `WIDEVINE_HELPER_CONFIG`) without contacting the provider, so it cannot tell whether the provider accepts the API key. Exits 0 if the file passes, 1 if not, and 2 with a one-line hint if no file is named.
- `--version`: show the version and contract number.
- `--help` or `-h`: show these commands.

Anything else prints the help to stderr and exits 2. None of these read stdin. Do not try them on `v0.1.0-alpha.3` or earlier: those ignore arguments and wait for a protocol message.

## Errors

On failure the relay tries to write one error message and exits with status 1:

```text
← {"version":1,"message":"error","error_code":"provider_unavailable","error":"the provider could not be reached or did not answer in time; try again later (provider_unavailable)"}
```

`error_code` is the stable value to act on. `error` is a sentence for a person, ending in the same code; audible-rs shows it in place of the code. Its wording can change between releases. Every sentence is fixed text written into the relay, listed in [problems.go](../cmd/media-key-relay/problems.go). Releases up to `v0.1.0-alpha.3` send no `error` field.

If writing to stdout fails, the relay exits without a complete error message: with status 1, or, if the stdout pipe was closed, terminated by `SIGPIPE` (the Go runtime's default). Clients must treat end of output or an incomplete line, followed by a nonzero exit status or termination by a signal, as a failure too.

| `error_code` | Meaning |
| --- | --- |
| `invalid_request` | A malformed, out-of-order or unexpected message from audible-rs, including a PSSH box or license response that fails validation. |
| `helper_configuration_error` | Missing or unsafe config file, bad settings, an unsupported platform, or the provider reported invalid credentials (HTTP 401). |
| `provider_unavailable` | Network failure, timeout (including HTTP 408), a redirect (3xx; redirects are not followed), rate limiting (HTTP 429) or a provider server error (5xx). Also sent when `SIGINT` or `SIGTERM` interrupts a provider call. |
| `provider_rejected` | The provider declined the request, including HTTP 403 and other 4xx statuses not listed above. |
| `invalid_provider_response` | The provider's reply was malformed, ambiguous or too large. |

Error messages never include provider diagnostics, file paths, setting values or other sensitive values. Other exit behavior:

- the relay exits 0 after sending `cached_keys` or `keys`, or when stdin closes after `check_ok`;
- it also exits 0, with no further output, if stdin closes while it is waiting for `license_response`. A bridge can use this to cancel a session. audible-rs currently kills the relay instead, for example when Audible declines the license request;
- `SIGINT` or `SIGTERM` during a provider call ends that call: the relay sends `provider_unavailable` and exits 1. At any other time these signals end the process as usual, with no message. A `SIGINT` that was already ignored when the relay started stays ignored.

Closing stdin during a provider call does not interrupt it, and the relay still writes its reply to that call. After `license_request` it reads on: a complete `license_response` already queued is processed as usual, and with nothing queued it reaches the end of input and exits 0. After `cached_keys`, `keys` or an error it exits as it otherwise would.

A clean exit on stdin closing requires the close to fall between messages. If stdin closes partway through a message (no trailing newline), the relay sends `invalid_request` and exits 1.

Each provider call has a 20-second timeout and is never retried. The relay doesn't time out while waiting for audible-rs's next message.
