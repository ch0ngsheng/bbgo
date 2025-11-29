# 发布流程

为新版本创建一个新分支：

```shell
git checkout -b release/v1.39.0 origin/main
```

## 1. 运行发布测试脚本

```shell
bash scripts/release-test.sh
```

## 2. 准备发布说明

您需要为下一个发布版本准备发布说明。

发布说明放在 `doc/release` 目录中。

如果您的下一个版本是 `v1.20.2`，那么您应该将发布说明放在以下文件中：

```
doc/release/v1.20.2.md
```

运行 changelog 脚本生成 changelog 模板：

```sh
bash utils/changelog.sh > doc/release/v1.20.2.md
```

编辑您的 changelog。

## 3. 进行发布

运行以下命令创建发布：

```sh
make version VERSION=v1.20.2
```

上述命令将：

- 更新并将迁移脚本编译为 go 文件。
- 在 go 代码中更新版本名称。
- 运行 git tag 创建标签。
- 运行 git push 推送创建的标签。

您可以前往 <https://github.com/c9s/bbgo/releases/v1.20.2> 修改 changelog

