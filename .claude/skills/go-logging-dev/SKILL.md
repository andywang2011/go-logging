---
name: go-logging-dev
description: >-
  Modify, extend, or fix the go-logging library (structured JSON logger). Use
  when the user asks to change go-logging itself — add sink/level/config
  options, fix masking or async-queue bugs, update docs — or when working code
  reveals a logging library defect. Not for "how to use logging in an app"
  (that is go-app-kit / demo-* work).
---

# Working on the go-logging library

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- **Leaf library**: must not import any other go-*. Standard library plus lumberjack only.
- No viper, no environment reads, no `log.Fatal`. `SetupFromConfig` is the only process-level exception.
- Redaction is on by default; PII, tokens and passwords must never reach the output in clear text.
- A breaking change to the public API → CHANGELOG plus a major tag. After any change, **ask the maintainer to tag**; do not touch the application side's `go.mod` and do not add a `replace`.
- Check the blast radius before changing anything: go-httplib, go-app-kit and every demo-* depend on this library.

## Procedure

1. Read the design constraints in [doc.go](../../../doc.go) and the existing API via `go doc .`; confirm the change does not break a constraint.
2. Implement, with unit tests: happy path, edges, and cases for the async queue, draining on close, and masking. Use an injectable fake.
3. Update the docs in step: `doc.go` when a constraint changes, `example_test.go` for a new Example, the README Quick start when the way the library is called changes, and `CHANGELOG.md`.
4. Verify with `go build ./... && go test ./...`; quote the error, not the whole log.
5. Tell the maintainer: a behaviour change needs a tagged release, and they upgrade the application side.

## Done checklist

- [ ] No new external dependency, no environment reads, no Fatal
- [ ] `go test ./...` passes; masking and async behaviour are covered by tests
- [ ] doc.go, CHANGELOG and examples are in step
- [ ] The affected downstream libraries are listed and a tag has been requested
