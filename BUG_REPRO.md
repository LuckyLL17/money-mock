# Bug 复现说明

## Bug 是什么

删除货币体系后，货币和商品等关联记录仍然残留在数据库中，形成孤立数据并污染后续查询。

## 如何触发

创建一个包含货币、商品等关联数据的体系，调用删除接口并确认返回成功，然后直接查询关联表。主体系消失后，关联记录仍可被查到。

## 根因

1、`internal/repository/system_repo.go` 中 `SystemRepo.Delete` 只删除体系主记录，没有在同一持久化边界内清理货币、兑换关系、商品、服务、工资、房产、事件和黑市条目。
2、`internal/model/currency_system.go` 中关联关系虽然声明了级联意图，但应用实际删除路径没有可靠执行全部关联清理，主表软删除与子表物理残留的生命周期语义不一致。
3、`internal/bootstrap/bootstrap.go` 中 SQLite 连接没有启用外键约束，数据库层无法自动补偿应用层遗漏的级联删除。
4、启动配置、模型关联和仓储删除三层生命周期契约不一致，导致删除成功后仍留下孤立资源；查询层过滤不能替代可靠的持久化清理。

## 运行指令

```bash
go test ./internal/repository -v -run '^TestDeleteRemovesAllRelatedRecords$' -count=1
go test ./internal/repository -v -run '^TestDeleteRegressionLeavesNoParent$' -count=1
```

## 错误信息

删除目标测试发现货币和商品关联记录各残留 1 条并失败；主体系删除回归用例通过。

## 错误堆栈

```text
=== RUN   TestDeleteRemovesAllRelatedRecords
    delete_cascade_test.go:50: orphaned related records remain: currencies=1 products=1
--- FAIL: TestDeleteRemovesAllRelatedRecords (0.01s)
FAIL
FAIL	currency-generator/internal/repository	0.456s
```
