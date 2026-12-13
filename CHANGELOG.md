# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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

## [Unreleased]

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

