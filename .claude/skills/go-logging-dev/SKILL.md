---
name: go-logging-dev
description: >-
  Modify, extend, or fix the go-logging library (structured JSON logger). Use
  when the user asks to change go-logging itself — add sink/level/config
  options, fix masking or async-queue bugs, update docs — or when working code
  reveals a logging library defect. Not for "how to use logging in an app"
  (that is go-app-kit / demo-* work).
---

# go-logging 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- **叶子库**：禁 import 其他 go-*；纯标准库 + lumberjack。
- 无 viper / 不读环境变量 / 无 `log.Fatal`；`SetupFromConfig` 是唯一进程级例外。
- 脱敏默认开启，禁明文 PII/token/密码进输出。
- 公共 API 破坏性变更 → CHANGELOG + major tag；改动后**提醒人打 tag**，不碰应用侧 go.mod、不加 replace。
- 改前查调用方影响面（go-httplib、go-app-kit、全部 demo-* 依赖它）。

## 流程

1. 读 [doc.go](../../../doc.go) 设计约束 + `go doc .` 现有 API，确认改动不破坏约束。
2. 实现 + 单测（happy path + 边界 + 异步队列/关闭排空/脱敏用例；可注入 fake）。
3. 同步文档：`doc.go`（约束变化）、`example_test.go`（新 Example）、README Quick start 与 Example 逐字一致、`CHANGELOG.md`。
4. 验证：`go build ./... && go test ./...`；贴 error 不贴全日志。
5. 告知人：行为变更需打 tag 发版，应用侧由人升级。

## Done checklist

- [ ] 无新外部依赖、无环境变量读取、无 Fatal
- [ ] `go test ./...` 通过；脱敏/异步行为有测试覆盖
- [ ] doc.go / CHANGELOG / example 已同步
- [ ] 已列出受影响上层库并提醒打 tag
