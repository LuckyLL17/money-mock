# Bug 复现说明

## Bug 是什么

极大的进位制输入会进入货币面值累乘路径，产生溢出结果并使生成接口返回服务器错误或异常数据。

## 如何触发

通过真实体系生成接口提交远大于正常范围的进位制，并观察响应状态、生成的进位制和货币面值。普通进位制输入应继续正常生成。

## 根因

1、`internal/service/currency_service.go` 的 `CurrencyService.Generate` 将未经安全约束的进位制继续传给生成器。
2、`internal/service/generator.go` 的 `Generator.Generate` 和 `genCurrencies` 直接累乘面值，极端进位制会使整数溢出为负数或零。
3、`genExchangeRates` 继续使用异常面值计算兑换比例，溢出结果沿生成服务和 HTTP 响应链路传播，形成跨层数据污染和运行时错误。

## 运行指令

```bash
go test ./internal/handler -v -run '^TestExtremeRadixDoesNotProduceInvalidValues$' -count=1
go test ./internal/handler -v -run '^TestNormalRadixGenerationRegression$' -count=1
```

## 错误信息

极端进位制目标测试稳定失败，接口返回 500；普通进位制回归测试通过。

## 错误堆栈

```text
=== RUN   TestExtremeRadixDoesNotProduceInvalidValues
    extreme_radix_test.go:51: extreme radix returned unexpected status 500
--- FAIL: TestExtremeRadixDoesNotProduceInvalidValues (0.05s)
FAIL
```

## Claude 修复结果

Claude 在服务层和生成器层建立安全进位制边界，并在面值累乘和兑换比例计算处增加溢出防护；极端输入被规整到安全上限，生成结果保持正值，普通输入继续成功。
