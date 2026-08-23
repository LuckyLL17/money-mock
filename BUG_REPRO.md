# Bug 复现说明

## Bug 是什么

客户端取消货币体系生成请求后，请求仍可能完成数据库写入，留下调用方已经放弃的体系记录。

## 如何触发

通过真实体系生成接口创建一个已取消的请求，并在请求上下文结束后观察接口响应和数据库中的体系数量。正常未取消请求应继续成功。

## 根因

1、`internal/service/currency_service.go` 的 `CurrencyService.Generate` 没有在生成和写入前后检查请求 Context 的取消状态。
2、`internal/repository/system_repo.go` 的 `SystemRepo.Create` 使用 `context.Background()` 替代请求上下文，使数据库事务无法响应客户端取消。
3、请求入口、货币服务和体系仓储之间的 Context 生命周期没有贯通，导致取消请求仍可能返回成功并产生持久化副作用。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestCancelledGenerationDoesNotPersist$' -count=1
go test ./internal/handler -v -run '^TestGenerationAfterCancellationRegression$' -count=1
```

## 错误信息

取消请求目标测试稳定失败，数据库中发现已经写入的体系；未取消请求的回归测试通过。

## 错误堆栈

```text
=== RUN   TestCancelledGenerationDoesNotPersist
    cancelled_generation_test.go:43: cancelled generation persisted 1 systems
--- FAIL: TestCancelledGenerationDoesNotPersist (0.06s)
FAIL
```

## Claude 修复结果

Claude 将请求 Context 传入仓储事务，并在生成和写入前后检查取消状态；若写入后发现取消，则清理已创建体系并返回取消错误。
