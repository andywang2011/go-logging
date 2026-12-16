# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.6.1] - 2026-12-16

### Documentation

- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Dropped a stale "released v0.2.0" note; `git tag` and this changelog are authoritative for versions.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.
- Removed a second `[Unreleased]` heading that sat above `0.4.0`.

## [0.6.0] - 2026-12-14

### Changed (breaking)

- `IsSetup` is now a function, `IsSetup()`. The old package variable was written under a lock and read without one (data race). Callers: `if !logging.IsSetup() {`. Tests that assigned `logging.IsSetup = true` should drop the assignment.

### Added

- `Shutdown(ctx)`: `Close` with a deadline; a stalled sink (blocked pipe) no longer hangs process exit. `Close()` is `Shutdown(context.Background())`; both are idempotent.
- `Config.Writer` (custom destination for the JSON lines, Output "std") and `Config.MaxLineBytes` (default 1 MiB): an oversized line has its request/response replaced by a notice instead of flooding the log.
- `NewSlogHandlerLevel(slog.Leveler)`: minimum level, for example a `*slog.LevelVar` to enable Debug at run time.

### Security

- The masker and `redact.DefaultRedactor` stop at 32 levels of nesting (`[max depth exceeded]`). A self-referencing map or slice in a log payload used to overflow the stack, which Go cannot recover from.
- A typed-nil `error` slog attribute no longer panics the caller.

### Fixed

- Caller (`v2`) detection matched `go-logging/` and `/mod/` in file paths, so a project in such a directory lost its file:line; it now matches the import path and `/pkg/mod/`.
- Replacing the pipeline no longer drains the old one while holding the lock that every log call takes.

### Fixed

- Async writes no longer round-trip the log item through JSON. That rewrote integers above 2^53 (snowflake ids) as float64 (`1234567890123456789` was logged as `1234567890123456800`) and dropped the whole line when `request`/`response` could not be encoded. Redaction now runs on the caller's goroutine and builds a fresh copy, so the worker never reads values the caller may still change.
- A payload that cannot be encoded (channel, func, NaN) no longer drops the line: only that field is replaced by `[unserializable value omitted]`.
- A log call can no longer panic or crash the process: a `String`/`Error` method on a nil pointer is reported as `[*T: panic while formatting: ...]`, a panicking `MarshalJSON` or sink is counted in `FailedLogs`, and the async worker recovers instead of killing the process.
- `OutputFmt` (colored console) is safe for concurrent use; the color counter was a data race.
- `redact.DefaultRedactor.RedactJSONBody` keeps numbers verbatim (same float64 rewrite) and rejects bodies with trailing data after the JSON value.
- `SetupFromConfig` builds and validates the new pipeline before replacing the old one; an invalid config (bad `Output`, bad `MaskFields`, bad `LogTopic`) leaves the running logger working instead of closing it.

### Security

- More fields are redacted by default: `session_key`, `sessionkey` (WeChat mini program session key), `credential`, `api_v3`, `aes_key`, `signing_key`, `auth_code`, `bank_account`; and the headers `X-Csrf-Token`, `X-Xsrf-Token`, `X-Amz-Security-Token`.

### Changed

- **Behaviour change:** `Config.Output` is validated. `""`, `std` and `stdout` mean stdout, `file` and `fmt` are unchanged, and any other value (a typo such as `fiel`) now returns an error instead of silently logging to stdout.
- `Logger` and the slog handler do no work (no caller lookup, no formatting) while no pipeline is installed; `slog.Handler.Enabled` reports false until `SetupFromConfig` succeeds.
- The slog handler reuses one `redact.DefaultRedactor` instead of allocating one per record.

### Added

- `Config.LogDir` (default `log`), `Config.FileMaxAgeDays` and `Config.FileCompress` for file output. `FileBackupCount == 0` still keeps every backup, so set a retention limit in production.

### Internal

- Files regrouped by responsibility: mask configuration in `mask.go`, `SetupFromConfig`/`IsSetup` in `core.go`, caller lookup in `caller.go`, `extra.go` renamed `ctx_legacy.go`.

## [0.5.2] - 2026-12-13

### Added

- Fuzz test for text masking (`FuzzMaskText`).

## [0.5.1] - 2026-12-12

## [0.5.0] - 2026-12-12

### Removed

- The nested `examples` module (now an `Example` function in `example_*_test.go`).

### Changed (BREAKING)

- Redaction moved to the new `redact` subpackage: `DefaultRedactor`, `Redactor`, `NewDefaultRedactor`, `DefaultSensitive*`, `SpreadMaps` and `Compress` are now `redact.*`. Packages that only need redaction no longer compile the logging pipeline.
- `Config.AESFields` is renamed `Config.MaskFields`.

### Removed (BREAKING)

- `Config.AESKey` and `ErrAESKeyUnsupported` (AES masking was removed in an earlier release; the field only existed to reject it).
- `CODE_OF_CONDUCT.md` and `CONTRIBUTING.md` from the repository.

### Changed

- `go` directive raised to 1.27.5; `review_p2_test.go` renamed `sink_hardening_test.go`.

## [0.4.0] - 2026-12-11

### Fixed

- `LogTopic` must be a single directory name; values with separators or `..` are now a setup error (P2 B22).
- Closing the async logger while writers were blocked on a full queue could panic. Sink errors are counted in `FailedLogs` instead of being dropped silently (P2 B107).

### Security

- **Breaking:** masking can no longer be switched off (SEC-007): `Config.AESDisabled`, `AttrOption.EncryptStatus` and the `EncryptStatus*` constants are removed, and `Core.Write` no longer takes a flag.
- **Breaking:** `Logger.GetContext` takes the parent context and keeps its cancellation (REL-006).
- Minimum Go version is now 1.27.4 (GO-2026-6859, `net/http` `MaxBytesReader` crash).
- `LogItem.Message` and `V1`-`V3` are scanned for `key=value` / `key: value` pairs with credential-like keys, `Bearer` tokens and `?code=` query parameters (S-047 item 4). Prose such as `error code=40001` is kept.
- Passwords inside request structs no longer reach logs (S-044). The log-item masker now masks structs, pointers, arrays and `json.Marshaler` values (including `json.RawMessage`) by their JSON keys; such payloads are written with keys in sorted order.
- Verification codes no longer reach logs (S-047). `DefaultRedactor` and the log-item masker now redact the whole JSON keys `otp`, `verify_code`, `sms_code`, `captcha` (any value type) and `code` (string values only; numeric status codes such as `{"code":40001}` are kept). `api_key` / `apikey` are added to the substring list. Do not add `code` to `DefaultSensitiveFields`.

### Added

- `DefaultSensitiveExactFields`, `DefaultSensitiveStringFields`, `DefaultRedactor.ExactFields` / `StringFields`, and `DefaultRedactor.RedactQuery(url.Values)`.

### Known gaps

- The text scan is pattern based: a secret written into a message without a recognisable key is not detected.

## [0.3.2] - 2026-11-30

### Added

- Preferred slog APIs: `DefaultSlog`, `SlogFromContext`, `ContextWithLogger`, and `NewSlogHandler` bridge into the existing `SetupFromConfig` pipeline (async queue / encodeSink).
- Context helpers `SetRequestID` / `SetTraceID` / `SetSpanID` (plus `RequestIDFromContext` / `TraceIDFromContext` / `SpanIDFromContext`) for correlation IDs on the slog path.
- `LogItem.TraceID` / `LogItem.SpanID` optional JSON fields (`trace_id` / `span_id`).

### Security

- `SetupFromConfig` always applies `DefaultSensitiveFields` for request/response masking; `AESFields` only adds extra keys.
- slog handler always applies `DefaultSensitiveFields` redaction on record attributes/maps.

### Changed

- Log `CreateTime` is formatted in UTC (including the slog bridge path).
- Prefer slog APIs for new code; legacy `Logger` facade (`Info` / `Warn` / `Error` / `New` / `SetRequestID` / `FromContext`) remains supported.

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).

### Security / Breaking

- Removed AES-ECB field masking; matched fields are always replaced with `***`
- `SetupFromConfig` now returns `ErrAESKeyUnsupported` when `Config.AESKey` is non-empty (`AESFields` / `AESDisabled` keep their names and now only control `***` masking)
- `DefaultRedactor.RedactJSONBody` returns `[non-json body omitted]` for non-JSON or unparseable bodies instead of echoing them

### Added

- `Redactor` interface and `DefaultRedactor` for HTTP header / JSON body redaction (shared by API frameworks)

## [0.1.0] - 2026-05-19

### Added

- Async log pipeline with bounded queue (default 4096) and drop-on-full policy
- Field-level masking (`***` or AES-ECB mask) before JSON encode
- File rotation via lumberjack, stdout/std/fmt outputs
- `Close()` for graceful drain; `DroppedLogs` / `WrittenLogs` counters
- Package-level concurrency safety (`coreMu`, `cryptoMu`)
- Level constants `LevelFatal` … `LevelInfo` for JSON `level` field

### Security

- Documented: AES masking is not a substitute for secrets management or transport encryption

[0.1.0]: https://github.com/andywang2011/go-logging/releases/tag/v0.1.0

