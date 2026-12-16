# go-logging

Structured JSON business logging keyed by `request_id` and v1–v3 dimensions, with rotation, async writes, and field masking.

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-logging.svg)](https://pkg.go.dev/github.com/andywang2011/go-logging)
[![test](https://github.com/andywang2011/go-logging/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-logging/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Install

```bash
go get github.com/andywang2011/go-logging@latest
```

## Quick start

```go
err := logging.SetupFromConfig(logging.Config{
	Output:      logging.OutputFmt,
	LogTopic:    "my-app",
})
if err != nil {
	// handle
}
defer logging.Close()

logging.New().Info("service started", nil, nil)
```

## Examples

Runnable examples are the `Example*` functions in `example_test.go`; they compile and run with the test suite and render on [pkg.go.dev](https://pkg.go.dev/github.com/andywang2011/go-logging#pkg-examples).

## License

MIT — see [LICENSE](LICENSE).
