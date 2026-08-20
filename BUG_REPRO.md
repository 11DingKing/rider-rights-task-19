# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

运维把会话时长或后台任务超时写成 tomorrow、0s 之类的无效环境变量后，服务仍能启动并悄悄沿用旧值，现场误以为新策略已经生效。请修复持续时间解析，让格式错误和非正数进入现有配置错误处理；测试只用于验收，测试文件不要编辑。

## 含 Bug 版本

- 仓库：11DingKing/rider-rights-task-19
- 仓库地址：https://github.com/11DingKing/rider-rights-task-19.git
- parent SHA：0e218248f7403ac42a495b9a56ee7bde190cd1a1

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/rider-rights-task-19.git bug-repro
cd bug-repro
git checkout --detach 0e218248f7403ac42a495b9a56ee7bde190cd1a1
go test ./internal/config -run "^TestInvalidDurationOverrideReportsError$" -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/config -run "^TestInvalidDurationOverrideReportsError$" -count=1
--- FAIL: TestInvalidDurationOverrideReportsError (0.00s)
    task19_test.go:12: invalid duration was silently ignored
FAIL
FAIL	riderguard/internal/config	0.067s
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
$ go test ./internal/config -run "^TestInvalidDurationOverrideReportsError$" -count=1
--- FAIL: TestInvalidDurationOverrideReportsError (0.00s)
    task19_test.go:12: invalid duration was silently ignored
FAIL
FAIL	riderguard/internal/config	0.006s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

修复后，非法格式、零值或负数持续时间必须保留原配置值并产生可见校验错误；合法正数持续时间仍应覆盖认证 TTL 和任务超时。定向测试、配置包测试及全量回归必须通过，不得删除、跳过或削弱测试。
