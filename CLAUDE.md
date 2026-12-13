# go-logging AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范全文见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-logging`：结构化 JSON 业务日志库（`request_id` + v1–v3 维度）。
- **叶子库**：禁 import 其他 go-*；被 go-httplib、go-app-kit 及全部 demo-* 依赖，改动影响面最大，改前先查调用方。
- 已发布 v0.2.0；应用侧依赖发布版本，本地联调走根 go.work。

## Commands

```bash
go build ./... && go test ./...   # 无 Makefile
go doc .                          # 查 API，优先于读实现
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `SetupFromConfig(cfg Config) error` | **进程级初始化**（文档化例外：允许进程级），退出必须 `Close` 排空异步队列 |
| `New() / NewV(v1,v2,v3) / NewLogger(reqid,v1,v2,v3)` | 取 Logger；`Info/Warn/ErrorL` 等方法 |
| `NewContext(reqid, v1, v2, v3)` | 注入 ctx（配合 `FromContext`） |
| `NewDefaultRedactor()` | 敏感字段脱敏器（`***` 掩码；非 JSON body 默认省略） |

能力：文件滚动（lumberjack）/ stdout / 彩色 fmt 三种 sink；异步写队列满则丢弃（可配阻塞）；额外脱敏字段通过 `Config.MaskFields` 注入（默认敏感字段见 `redact` 子包）。

## 设计约束（doc.go 为事实源，改动须同步）

- 无 viper、不读环境变量、无 `log.Fatal`、无包级单例（`SetupFromConfig` 是唯一文档化例外）。
- 纯标准库 + lumberjack；错误返回 `error`。
- 脱敏默认开启：禁明文输出 PII/token/密码。

## 改库规则

- 文件边界（详见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md) “File boundaries”）：`config.go` 配置与 Output 校验；`core.go` 管线生命周期（`SetupFromConfig`/`Close`/`writeLog`）；`logging.go` Logger 与日志条目；`mask.go` 脱敏配置与规则；`caller.go` 调用方定位；`encode_sink.go`/`async.go` 写入。入参/出参类型不另建公共文件。

- 公共 API 破坏性变更 → `CHANGELOG.md` + major；任何对外行为变更 → CHANGELOG + 提醒人打 tag，**不要**自己改应用侧 go.mod 或加 replace。
- README 仅四段（Install/Quick start/Examples/License）；Quick start 与 `example_test.go` 的 `Example*` 保持逐字一致。
- 测试：happy path + 边界 + `mock_test.go`/可注入 fake；`go test ./...` 绿了才算完。
- 不提交 `coverage.out`/`.env`/凭证；导出标识符英文 godoc。

## 文档索引

[doc.go](doc.go)（设计约束）· [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
