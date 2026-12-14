// Package logging provides structured JSON business logs keyed by request_id and v1–v3 dimensions.
//
// Design constraints (for use in application frameworks):
//   - No viper, no log.Fatal inside the library.
//   - ConfigDefault() supplies async queue defaults; Output must still be set for Setup.
//   - Config is injected by the caller via SetupFromConfig (process-level; call once, then Close).
//   - Call Close (or Shutdown(ctx), which bounds the wait) before process exit to drain the async queue.
//   - IsSetup() reports whether a pipeline is installed; it is safe for concurrent use.
//   - Config.Writer sends the lines to a custom io.Writer; Config.MaxLineBytes caps one line (default 1 MiB).
//
// Features:
//   - File rotation (lumberjack, with LogDir, FileMaxAgeDays and FileCompress), stdout, or colored fmt output.
//   - Output is validated: "", "std" and "stdout" mean stdout; an unknown value is an error.
//   - Async writes with drop-on-full (default) or optional blocking mode.
//   - Field-level masking with "***" for sensitive request/response fields (no AES).
//   - Config.MaskFields adds extra keys to the always-on "***" masking (redact.DefaultSensitiveFields).
//   - redact.DefaultRedactor.RedactJSONBody replaces non-JSON bodies with "[non-json body omitted]".
//   - Preferred slog APIs: DefaultSlog / SlogFromContext / NewSlogHandler bridge into SetupFromConfig
//     (UTC timestamps, context request_id/trace_id/span_id, redact.DefaultSensitiveFields redaction).
//     Legacy Logger (Info/Warn/Error/New/SetRequestID/FromContext) remains fully supported.
package logging
