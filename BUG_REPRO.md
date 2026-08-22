# Bug 复现说明

## Bug 是什么

并发生成货币体系时，多个请求共享的生成器状态没有得到安全保护，可能出现数据竞争、批次标识冲突或生成内容异常。

## 如何触发

让多个用户同时通过体系生成接口发起生成请求，使请求并行进入货币服务和同一个生成器实例。并发执行期间，生成器会同时更新批次状态并使用共享随机源。

## 根因

1、`internal/service/generator.go` 中 `Generator.nextGenerationID` 直接读写共享批次计数，多个并发生成请求没有同步，导致批次状态发生读写竞争。
2、`internal/service/generator.go` 中 `Generator.Generate` 及其描述和章节生成路径继续使用同一个共享随机源，并发调用 `math/rand.Rand` 的非并发安全状态，触发随机源读写竞争。
3、`internal/service/currency_service.go` 中 `CurrencyService.Generate` 将同一个生成器实例接入真实生成服务并返回生成结果，未在服务与生成器之间建立并发安全边界。
4、上述货币服务、生成器和体系模型之间的共享状态共同造成运行时数据竞争；这不是删除批次信息或降低请求并发就能解决的单点逻辑问题。

## 运行指令

```bash
go test ./internal/service -race -v -run '^TestSequentialGeneratorRegression$' -count=20 -exec='env GORACE=log_path=/tmp/money005-race'
go test ./internal/service -race -v -run '^TestConcurrentGeneratorStateIsSafe$' -count=20 -exec='env GORACE=log_path=/tmp/money005-race'
```

## 错误信息

并发生成测试在 `TestConcurrentGeneratorStateIsSafe` 中检测到数据竞争并失败；竞争同时出现在批次标识生成和共享随机源使用路径。顺序生成回归测试保持通过。

## 错误堆栈

```text
=== RUN   TestConcurrentGeneratorStateIsSafe
==================
WARNING: DATA RACE
Read at 0x00c0001e3238 by goroutine 23:
  currency-generator/internal/service.(*Generator).nextGenerationID()
      .../internal/service/generator.go:101 +0x44
  currency-generator/internal/service.(*Generator).Generate()
      .../internal/service/generator.go:28 +0x40
  currency-generator/internal/service.TestConcurrentGeneratorStateIsSafe.func1()
      .../internal/service/generator_concurrency_test.go:22 +0x110

Previous write at 0x00c0001e3238 by goroutine 9:
  currency-generator/internal/service.(*Generator).nextGenerationID()
      .../internal/service/generator.go:101 +0x58
  currency-generator/internal/service.(*Generator).Generate()
      .../internal/service/generator.go:28 +0x40
  currency-generator/internal/service.TestConcurrentGeneratorStateIsSafe.func1()
      .../internal/service/generator_concurrency_test.go:22 +0x110
```
