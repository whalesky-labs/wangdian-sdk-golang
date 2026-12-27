# 维护指南

## 本地检查

使用 Go 1.24 及以上版本、Make 和 Python 3.9 及以上版本。常规检查使用仓库内的接口快照。

```sh
make check-generated
make check
make example
python3 -B -m unittest discover -s scripts
python3 scripts/release_changelog.py check
```

`make check-generated` 只读比对生成结果，报告缺失、已修改或过期的文件。
`make check` 检查依赖、格式、构建、`go vet` 和竞态测试。
[接口测试](catalog_test.go)通过本地传输逐个调用索引中的公开方法。
文档检查使用 `npx --yes markdownlint-cli2@0.18.1 '*.md' 'docs/*.md'`。

## 更新接口

1. 对照[核对记录](docs/verification.md)，更新[接口定义](cmd/sdkgen/catalog.json)。
   `args` 按传参顺序排列，`?` 标记可选标量，单元素数组描述列表项，`result` 描述 `data`。
2. 在[字段说明](cmd/sdkgen/fields.json)中维护 `common` 通用说明。
   同名字段的语义差异写入 `methods` 下对应的接口名，路径从 `args` 或 `result.data` 开始，
   例如 `args.params.status` 和 `result.data.order.status`。列表项沿用列表路径。
3. 准备官方 PHP、Python、C# 和 Java 源码包及旧 PHP 项目。
   三个带日期的目录使用[快照日期](cmd/sdkgen/version.txt)，Java 目录为 `java/WdtSDK`。
   升级上游版本时同步修改快照日期。
4. 运行下列命令并检查差异。`make sync` 仅读取本地源码并更新[来源对照表](cmd/sdkgen/sources.csv)。
   生成器从仓库快照生成客户端、独立接口文件、来源版本和接口索引。

```sh
make sync SDK_SOURCE="$HOME/Downloads" LEGACY_PHP="../wangdian-sdk-php"
make generate
make check-generated
make check
```

新增或移除接口时同步更新测试中的数量、README 和核对记录。提交快照及生成结果，原始包可存放在 `.upstream/`。

## 变更记录

每个含代码或文档改动的提交都要在 [CHANGELOG.md](CHANGELOG.md) 的 `[Unreleased]` 中新增或完善单行摘要。
三级标题可使用新增、优化、修复、变更、安全、废弃或移除。暂存后检查并预览版本说明。

```sh
make changelog-check
make release-notes TAG=v0.1.0
```

分支推送和拉取请求触发 Go 1.24 与稳定版检查。推送 `v0.x.y` 或 `v1.x.y` 标签后，
发布工作流会复用 CI，核对标签指向，按变更记录创建 GitHub Release，再在新项目中验证模块安装。
带预发布后缀的标签会生成预发布版本。

发布后运行 `make changelog-sync`。该命令通过已登录的 GitHub CLI 获取发布记录，
按 UTC 日期归档，并保留发布后新增的条目。
