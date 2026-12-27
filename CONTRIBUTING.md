# 维护指南

## 本地检查

使用 Go 1.24 及以上版本、Make 和 Python 3.9 及以上版本。常规检查使用仓库内的接口快照。

```sh
make check-generated
make check
make example
make check-install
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

## 发布流程

分支推送和拉取请求触发 [Go SDK 工作流](.github/workflows/ci.yml)。
CI 校验逐次提交的摘要、历史归档和 Markdown，使用 Go 1.24 和稳定版检查生成结果、构建、竞态测试和示例。
`make check-install` 在临时 Go 模块中通过 `replace` 引用当前源码，关闭工作区和模块代理，运行店铺查询示例。

### 发布预演

在 GitHub 打开 [Actions → Release][release]，选择 **Run workflow**，选择待验证分支并输入版本号。
也可从仓库根目录运行以下命令。示例使用 `v0.1.0`，预发布版本可使用 `v0.1.0-rc.1`。

```sh
gh workflow run release.yml --ref main -f version=v0.1.0
```

预演会在运行摘要中展示版本号、提交 SHA 和发布正文，并执行完整 CI。创建发布与线上安装两个任务会跳过。
当前模块路径支持 `v0.x.y` 和 `v1.x.y`，各段数字须使用规范形式，版本号省略构建元数据。

### 推送版本标签

确认预演通过后，将下面的 `sha` 替换为预演摘要中的完整提交 SHA，`tag` 替换为目标版本。
推送该标签即触发[发布工作流](.github/workflows/release.yml)。

```sh
git fetch origin --tags
tag=v0.1.0
sha=已验证的提交SHA
git tag -a "$tag" "$sha" -m "$tag"
git push origin "refs/tags/$tag"
```

工作流复用 CI，核对远端标签指向和已测试的提交，再用标签中的变更记录创建 GitHub Release。
带预发布后缀的标签会生成预发布版本。随后从 Go 模块代理安装指定版本，核对版本号并执行店铺查询。
Go Reference 收录进度会显示在运行摘要或警告中。

如果代理同步延迟导致安装验证失败，可在 Actions 中重跑失败的任务。
重跑整个流程时，发布任务会校验已有 Release 的草稿状态、预发布标记和正文。

### 归档已发布版本

发布成功后，在下一次提交前通过已登录的 GitHub CLI 同步发布记录。

```sh
git fetch origin --tags
make changelog-sync
git diff -- CHANGELOG.md
```

同步脚本按 UTC 日期归档并保留后续新增的条目。检查差异后提交更新的版本索引。

[release]: https://github.com/whalesky-labs/wangdian-sdk-golang/actions/workflows/release.yml
