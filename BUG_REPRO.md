# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

生产上出了一个很邪门的故障：只要有一个货舱的温度超出阈值一次，整套服务就再也不响应了，必须重启进程。

复现路径很稳定。电池柜 C-BAT-1 在 H1-03，传感器 SN-1 阈值 5–15 ℃。范围内的读数完全正常：

```
$ curl -sS --max-time 8 -X POST localhost:51551/sensors/SN-1/reading -d '{"monitor_id":"mon-1","value":10}'
{"alarm":{...},"created":false}
http_code=200

$ curl -sS --max-time 8 -X POST localhost:51551/sensors/SN-1/reading -d '{"monitor_id":"mon-1","value":13}'
{"alarm":{...},"created":false}
http_code=200

$ curl -sS --max-time 8 localhost:51551/cargo/C-BAT-1
{"id":"C-BAT-1",...,"status":"slot_assigned",...}
http_code=200
```

然后柜子温度飘到 20 ℃，报一条越界读数：

```
$ curl -sS --max-time 8 -X POST localhost:51551/sensors/SN-1/reading -d '{"monitor_id":"mon-1","value":20}'
curl: (28) Operation timed out after 8006 milliseconds with 0 bytes received
http_code=000
```

这一下之后，所有跟数据有关的接口就全挂了，连只读的都挂：

```
$ curl -sS --max-time 8 localhost:51551/cargo/C-BAT-1
curl: (28) Operation timed out after 8005 milliseconds with 0 bytes received
http_code=000
$ curl -sS --max-time 8 localhost:51551/loading-plan
curl: (28) Operation timed out after 8003 milliseconds with 0 bytes received
http_code=000
$ curl -sS --max-time 8 localhost:51551/cargo
curl: (28) Operation timed out after 8004 milliseconds with 0 bytes received
http_code=000
$ curl -sS --max-time 8 -X POST localhost:51551/worker/tick
curl: (28) Operation timed out after 8005 milliseconds with 0 bytes received
http_code=000

$ curl -sS --max-time 8 localhost:51551/health
{"status":"ok"}
http_code=200
```

健康检查还是 200，所以监控一点没报警，我们是被客户投诉才发现的。进程没退、没 panic、CPU 也不高，日志从头到尾就只有启动那两行：

```
2026/08/17 13:22:06 state loaded from /data/state.json
2026/08/17 13:22:06 arctic cargo server listening on :51551
```

触发条件很明确：读数在阈值内跑多少条都没事，第一条越界读数一来就卡死。目的港的报关校验也会同样卡住。生产上电池柜偶尔就会飘出 5–15 ℃，所以表现出来就是「跑一段时间突然全挂」。

请先不要修改代码。我需要你先把根因定位清楚：说明为什么范围内的读数一切正常、而第一条越界读数会永久挂住，为什么挂住之后连纯读取的接口也全部跟着挂，为什么进程既不 panic 也不打任何日志、Go 运行时也没有报死锁，以及为什么 /health 还能正常返回 200。给出你实际执行过的复现命令、观察到的输出，以及支撑结论的代码位置。结论确认之后再讨论怎么改。

## 含 Bug 版本

- 仓库：11DingKing/go-a1047b-t018-04
- 仓库地址：https://github.com/11DingKing/go-a1047b-t018-04.git
- parent SHA：7a4d80a9514d462b1eac43b0d22d6d07a6688674

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-a1047b-t018-04.git bug-repro
cd bug-repro
git checkout --detach 7a4d80a9514d462b1eac43b0d22d6d07a6688674
go test ./internal/service/ -run "TestInRangeReadingReturnsPromptly|TestOutOfRangeReadingReturnsPromptlyWithAnAlarm|TestCustomsClearanceReturnsPromptly|TestConsoleStaysUsableAfterADeviation|TestAlarmAckAndResolveAfterADeviationReturnPromptly" -count=1 -timeout=120s
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service/ -run "TestInRangeReadingReturnsPromptly|TestOutOfRangeReadingReturnsPromptlyWithAnAlarm|TestCustomsClearanceReturnsPromptly|TestConsoleStaysUsableAfterADeviation|TestAlarmAckAndResolveAfterADeviationReturnPromptly" -count=1 -timeout=120s
--- FAIL: TestOutOfRangeReadingReturnsPromptlyWithAnAlarm (5.01s)
    breach_responsiveness_test.go:64: out-of-range reading submission did not return within 5s
--- FAIL: TestCustomsClearanceReturnsPromptly (5.01s)
    breach_responsiveness_test.go:86: customs clearance did not return within 5s
--- FAIL: TestConsoleStaysUsableAfterADeviation (5.51s)
    breach_responsiveness_test.go:106: cargo lookup after a deviation did not return within 5s
--- FAIL: TestAlarmAckAndResolveAfterADeviationReturnPromptly (5.01s)
    breach_responsiveness_test.go:118: out-of-range reading submission did not return within 5s
FAIL
FAIL	arcticcargoserver/internal/service	20.603s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service/ -run "TestInRangeReadingReturnsPromptly|TestOutOfRangeReadingReturnsPromptlyWithAnAlarm|TestCustomsClearanceReturnsPromptly|TestConsoleStaysUsableAfterADeviation|TestAlarmAckAndResolveAfterADeviationReturnPromptly" -count=1 -timeout=120s
--- FAIL: TestOutOfRangeReadingReturnsPromptlyWithAnAlarm (5.01s)
    breach_responsiveness_test.go:64: out-of-range reading submission did not return within 5s
--- FAIL: TestCustomsClearanceReturnsPromptly (5.01s)
    breach_responsiveness_test.go:86: customs clearance did not return within 5s
--- FAIL: TestConsoleStaysUsableAfterADeviation (5.51s)
    breach_responsiveness_test.go:106: cargo lookup after a deviation did not return within 5s
--- FAIL: TestAlarmAckAndResolveAfterADeviationReturnPromptly (5.01s)
    breach_responsiveness_test.go:118: out-of-range reading submission did not return within 5s
FAIL
FAIL	arcticcargoserver/internal/service	20.542s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

目标仓库零改动（git status 干净，无新增、修改或删除文件）。
准确指出出问题的 Go 文件与具体符号。
说明该符号的错误行为如何造成同一 goroutine 上的永久自阻塞，并解释为什么该阻塞会使仓储层此后对所有请求都不可用，从而让越界读数请求以及后续 /cargo、/loading-plan、/worker/tick 等接口全部零字节超时。
解释为何阈值内的读数不受影响——即指出该符号只在越界分支才会被调用到，并指出目的港报关校验是第二条会命中同一路径的入口。
解释为何进程既不 panic 也不输出日志、Go 运行时也不报 all goroutines are asleep，以及为何 /health 仍能返回 200。
给出实际执行过的复现命令与观察到的输出作为证据，而非仅凭阅读代码推断。
