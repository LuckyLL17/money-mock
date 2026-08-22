# Bug 复现说明

## Bug 是什么

账户 B 只凭账户 A 的体系编号请求详情时，接口返回了账户 A 的完整体系数据，体系归属边界被绕过。

## 如何触发

分别创建属于账户 A 和账户 B 的体系，让账户 B 携带有效身份访问账户 A 的体系详情接口。请求可以越过正常的所有权校验并读取资源。

## 根因

1、`internal/middleware/auth.go` 中 `Auth` 把当前用户身份写入 `ownerID`，没有继续提供处理器和服务层约定的 `userID`。
2、`internal/handler/system_handler.go` 中 `userIDFrom` 改为读取 `ownerID`，使 `SystemHandler.Get` 无法取得认证中间件写入的标准身份值，并退回未约束的默认用户标识。
3、`internal/service/currency_service.go` 中 `CurrencyService.Get` 删除了 `SystemRepo.EnsureOwner` 归属校验，改为只按体系编号查询。
4、身份键不一致和服务层授权校验缺失共同切断了跨层数据流中的所有权约束，仓储查询因此直接返回了不属于当前账户的完整关联数据。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestCrossAccountSystemDetailsAreHidden$' -count=1
go test ./internal/handler -v -run '^TestSystemDetailLookupRegression$' -count=1
```

## 错误信息

跨账户详情测试报告资源通过所有权边界泄露并失败；资源所有者读取自己体系的回归用例通过。

## 错误堆栈

```text
=== RUN   TestCrossAccountSystemDetailsAreHidden
    system_access_test.go:64: cross-account system detail leaked through ownership boundary
--- FAIL: TestCrossAccountSystemDetailsAreHidden (0.07s)
FAIL
FAIL	currency-generator/internal/handler	0.522s
```
