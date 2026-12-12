# go-logging

[![test](https://github.com/andywang2011/go-logging/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-logging/actions/workflows/test.yml)

Structured JSON business logging keyed by `request_id` and v1–v3 dimensions, with rotation, async writes, and field masking.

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

Runnable examples are in the `example_test.go` files and render on pkg.go.dev (see `ExampleFromContext` for request-scoped logging).

## License

MIT — see [LICENSE](LICENSE).
