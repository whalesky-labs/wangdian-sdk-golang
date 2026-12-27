<!-- markdownlint-configure-file {"MD024":{"siblings_only":true}} -->
# 变更记录

版本正文和归档方式见[维护指南](CONTRIBUTING.md#变更记录)。

## [Unreleased]

## 已发布版本索引

| 版本 | 发布日期（UTC） | 源码 SHA |
| --- | --- | --- |
| [v0.1.0](https://github.com/whalesky-labs/wangdian-sdk-golang/releases/tag/v0.1.0) | 2026-12-27 | [3741f5532060](https://github.com/whalesky-labs/wangdian-sdk-golang/commit/3741f5532060d0bb46a4d76d5d4b1289f1764998) |

## [v0.1.0] - 2026-12-27

### 新增

- 支持旺店通 ERP 旗舰版 OpenAPI 签名、多商户接入、分页查询和脚本扩展。
- 提供 10 个业务模块、190 个强类型方法和 424 个通用调用条目，每个强类型方法独立成文件。
- 请求和响应字段提供中文注释，接口索引可跳转到官方文档、方法和类型定义。
- 支持通过 `ValidationError` 定位无效参数，并保留 JSON 编码错误链。
- 提供店铺查询、跨商户订单翻页示例和从原 PHP 封装迁移的对照表。
- 支持离线生成、五份 SDK 源码核对、双版本 CI 和按标签生成发布说明。
- 支持在 GitHub Actions 手动预演发布，并在独立 Go 项目中验证 SDK 导入和店铺查询。
- 项目原创代码采用 MIT 许可证，提供最新版本及固定版本的 Go Modules 安装说明。

### 修复

- 统一发布预览和正式发布的标签校验，允许不同版本的变更记录使用相同分类标题。
