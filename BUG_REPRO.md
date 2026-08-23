# Bug 复现说明

## Bug 是什么

货币体系的部分编辑请求只更新一个内容时，另一个已经保存的内容会被空值覆盖，造成体系状态丢失。

## 如何触发

先创建带有名称和描述的体系，再通过真实编辑接口只提交名称，随后查询体系详情。只提交描述以及同时提交两个内容的正常编辑路径也应保持可用。

## 根因

1、`internal/model/dto.go` 的 `SystemUpdateRequest` 把可选编辑内容表示为普通字符串，无法区分未提交字段和显式提交空字符串。
2、`internal/service/currency_service.go` 的 `CurrencyService.Update` 无条件把请求中的两个字符串写回体系，未提交内容因此覆盖原值。
3、请求模型和服务更新逻辑共同破坏了主表状态一致性，后续详情和导出读取到的是被清空后的状态。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestPartialSystemUpdatePreservesExistingContent$' -count=1
go test ./internal/handler -v -run '^TestCompleteSystemUpdateRegression$' -count=1
```

## 错误信息

部分更新目标测试稳定失败，详情中的描述被清空；同时提交两个内容的回归测试通过。

## 错误堆栈

```text
=== RUN   TestPartialSystemUpdatePreservesExistingContent
    partial_update_test.go:38: partial update cleared description: got "", want "蒸汽朋克经济体系"
--- FAIL: TestPartialSystemUpdatePreservesExistingContent (0.06s)
FAIL
```

## Claude 修复结果

Claude 恢复指针字段表示，让请求模型区分未提交和显式空值，并在服务层只更新实际提交的内容；完整编辑仍同时更新两个字段。
