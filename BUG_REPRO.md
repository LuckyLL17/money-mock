# Bug 复现说明

## Bug 是什么

并发注册同一账号时，注册链路没有保持账号唯一性和首位管理员判定的一致性，可能把同一账号写入多条用户记录。

## 如何触发

让多个请求同时通过注册接口提交相同的用户名和邮箱。请求会并行进入认证服务的存在性检查、用户数量统计和用户写入流程。

## 根因

1、`internal/service/auth_service.go` 中 `AuthService.Register` 将并发协调锁声明在方法调用内部，每次请求获得的都是不同的锁，因此不能保护多个请求之间的检查、角色判定和写入临界区。
2、`internal/repository/user_repo.go` 中 `UserRepo.Create` 关闭了 GORM 默认事务，削弱了注册写入与数据库约束之间的原子边界。
3、`internal/model/user.go` 中 `User` 的用户名和邮箱字段失去了唯一索引，数据库无法作为最后一道一致性防线拒绝重复记录。
4、上述跨服务、仓储和模型的组合使多个请求都能通过前置检查并完成写入，形成并发状态污染；这不是单纯的响应文案问题。

## 运行指令

```bash
go test ./internal/handler -race -v -run '^TestConcurrentRegistrationIntegrity$' -count=20
go test ./internal/handler -race -v -run '^TestSequentialRegistrationRegression$' -count=20
```

## 错误信息

并发注册测试报告同一账号被持久化为 8 条用户记录，目标测试失败；顺序注册回归用例通过。

## 错误堆栈

```text
=== RUN   TestConcurrentRegistrationIntegrity
    registration_integrity_test.go:68: duplicate account persisted: got 8 users after concurrent registration
--- FAIL: TestConcurrentRegistrationIntegrity (1.20s)
FAIL
FAIL	currency-generator/internal/handler	1.20s
```
