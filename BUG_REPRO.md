# Bug 复现说明

## Bug 是什么

注册写入遇到数据库唯一约束冲突时，错误经过仓储和认证服务后失去原始错误身份，HTTP 层把账户冲突错误返回成服务器错误。

## 如何触发

先写入一个已占用用户名的用户，再通过注册接口提交相同用户名。底层数据库会拒绝插入，但上层无法再识别这是账户冲突。

## 根因

1、`internal/repository/user_repo.go` 中 `UserRepo.Create` 使用字符串格式化包装数据库错误，丢弃了可供 `errors.Is` 判断的原始错误链。
2、`internal/service/auth_service.go` 中 `AuthService.Register` 继续包装已经失去身份的仓储错误，服务层无法把数据库冲突恢复为 `ErrAccountExists`。
3、`internal/handler/auth_handler.go` 中注册处理器使用直接相等比较而不是错误链判断，因此即使底层保留了包装关系也可能错误分类。
4、跨仓储、服务和 HTTP 三层的错误传播链断裂导致账户冲突被映射为服务器错误，正常注册路径仍可成功。

## 运行指令

```bash
go test ./internal/handler -race -v -run '^TestRegistrationDatabaseConflictIsHTTPConflict$' -count=20
go test ./internal/handler -race -v -run '^TestRegistrationNormalFlowRegression$' -count=20
```

## 错误信息

数据库唯一约束已经触发，但 HTTP 统计结果显示创建成功 1 次、冲突 0 次、服务器错误 1 次，目标测试失败；正常注册回归用例通过。

## 错误堆栈

```text
=== RUN   TestRegistrationDatabaseConflictIsHTTPConflict
2026/08/22 10:58:27 /private/var/folders/.../env/internal/repository/user_repo.go:27 UNIQUE constraint failed: users.username
    registration_error_test.go:74: database conflict was misclassified: created=1 conflicts=0 servers=1
--- FAIL: TestRegistrationDatabaseConflictIsHTTPConflict (0.58s)
FAIL
FAIL	currency-generator/internal/handler	0.58s
```
