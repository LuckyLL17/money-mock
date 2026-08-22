# Bug 复现说明

## Bug 是什么

多章节重生成时，前面章节已经写入成功，后续章节失败后仍然保留了前面章节的新数据，失败响应与持久化状态不一致。

## 如何触发

提交包含多个章节的重生成请求，并让后续章节在生成或写入阶段失败。服务会先替换前面的章节，再返回错误，调用前的完整状态无法恢复。

## 根因

1、`internal/service/currency_service.go` 中 `CurrencyService.Regenerate` 逐章节调用仓储替换，失败时只返回带有已完成章节信息的错误，没有把整个批次放入统一事务。
2、`internal/repository/system_repo.go` 中 `SystemRepo.ReplaceSection` 将删除和创建包在单章节事务内，并在提交后再执行写入，事务范围没有覆盖多个章节的完整批次。
3、`internal/handler/system_handler.go` 中 `SystemHandler.Regenerate` 虽然复制了章节参数，但仍按原有逐章节服务调用路径执行，无法恢复跨章节原子性。
4、删除、提交和错误返回的顺序造成部分提交和状态污染：前面章节已经落库，后面失败只影响当前章节，客户端收到失败响应时数据库已被污染。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestFailedMultiSectionRegenerationRollsBack$' -count=1
go test ./internal/handler -v -run '^TestSingleSectionRegenerationRegression$' -count=1
```

## 错误信息

多章节失败测试发现前面章节已经提交，数据库中出现额外的货币记录并失败；单章节重生成回归用例通过。

## 错误堆栈

```text
=== RUN   TestFailedMultiSectionRegenerationRollsBack
    regenerate_atomicity_test.go:52: partial regeneration committed before failure: [{ID:1 SystemID:1 ...} {ID:4 SystemID:1 ...}]
--- FAIL: TestFailedMultiSectionRegenerationRollsBack (0.01s)
FAIL
FAIL	currency-generator/internal/handler	0.481s
```
