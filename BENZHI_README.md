# BENZHI_README

## 项目说明

- 项目：11DingKing/go-a1047b-t018-04
- 项目用途：Temperature-controlled cargo compartment management backend for an Arctic-express shipping line. It coordinates five parties — cargo owner, slot dispatcher, temperature monitoring officer, ship's chief officer and destination-port customs specialist — across a 20-day high-latitude voyage where heat-sensitive goods (energy storage cabinets, power batteries, photovoltaic components) must stay within regulated temperature ranges.
- Go 工具链：`golang:1.26`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/arcticcargoserver

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-84-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-84-arm64 linux/arm64
docker run -it benzhi-task-84-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-84-arm64:latest
```

## 题目验证命令

1. 预期退出码 1：`go test ./internal/service/ -run "TestInRangeReadingReturnsPromptly|TestOutOfRangeReadingReturnsPromptlyWithAnAlarm|TestCustomsClearanceReturnsPromptly|TestConsoleStaysUsableAfterADeviation|TestAlarmAckAndResolveAfterADeviationReturnPromptly" -count=1 -timeout=120s`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。
