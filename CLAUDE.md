# go-logging AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in [doc.go](doc.go). The
> monorepo this library is developed in holds a wider authoring standard and a
> module index, but neither is published here and nothing here depends on them.

## Scope

- Standalone module `github.com/andywang2011/go-logging`: structured JSON business logging (`request_id` plus the v1–v3 dimensions).
- **Leaf library**: must not import any other go-*. go-httplib, go-app-kit and every demo-* depend on it, so a change here has the widest blast radius — check the callers first.
- `git tag` and the CHANGELOG are authoritative for versions. Consumers depend on published versions; cross-module development against an unreleased change happens in the upstream monorepo's workspace, so it never needs a `replace` here.

## Commands

```bash
go build ./... && go test ./...   # no Makefile
go doc .                          # read the API here rather than the implementation
```

## API overview (see doc.go / README for detail)

| Entry point | Notes |
|---|---|
| `SetupFromConfig(cfg Config) error` | **Process-level initialisation** — the one documented exception to the no-singleton rule. `Close` on exit is required to drain the async queue |
| `New() / NewV(v1,v2,v3) / NewLogger(reqid,v1,v2,v3)` | Obtain a Logger; methods are `Info` / `Warn` / `ErrorL` and friends |
| `NewContext(reqid, v1, v2, v3)` | Put a logger in a context (pairs with `FromContext`) |
| `NewDefaultRedactor()` | Sensitive-field redactor (`***` mask; a non-JSON body is omitted by default) |

Capabilities: three sinks — rotating file (lumberjack), stdout, and coloured fmt. The async write queue drops when full (blocking is configurable). Extra fields to mask are injected through `Config.MaskFields`; the default sensitive fields live in the `redact` subpackage.

## Design constraints (doc.go is the source of truth; keep it in step)

- No viper, no environment reads, no `log.Fatal`, no package-level singletons (`SetupFromConfig` is the one documented exception).
- Standard library plus lumberjack only; errors are returned as `error`.
- Redaction is on by default: never emit PII, tokens or passwords in clear text.

## Rules for changing this library

- File boundaries (one file, one job): `config.go` holds configuration and Output validation; `core.go` the pipeline lifecycle (`SetupFromConfig` / `Close` / `writeLog`); `logging.go` the Logger and log entries; `mask.go` redaction config and rules; `caller.go` caller lookup; `encode_sink.go` and `async.go` the writing path. Request and response types do not get a shared file of their own.
- A breaking change to the public API → `CHANGELOG.md` plus a major version. Any change in outward behaviour → CHANGELOG, then **ask the maintainer to tag**. Do **not** edit the application side's `go.mod` yourself, and do not add a `replace`.
- The README has exactly four sections (Install / Quick start / Examples / License). The Quick start shows how an application actually calls the library and must contain no test scaffolding (no `httptest`, no fake server, no recorder); `example_test.go` carries the compiled proof, and the two no longer have to match word for word. Every exported identifier carries English godoc.go`.
- Tests: happy path plus edges, with `mock_test.go` or an injectable fake. The work is not done until `go test ./...` is green.
- Never commit `coverage.out`, `.env` or credentials. Every exported identifier carries English godoc.

## Document index

[doc.go](doc.go) (design constraints) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [CONTRIBUTING.md](CONTRIBUTING.md)
