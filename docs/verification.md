# 接口核对记录

[返回首页](../README.md) · [接口索引](api.md) · [来源对照表](../cmd/sdkgen/sources.csv)

## 来源与覆盖

以[旺店通旗舰版接口目录][catalog]中的 190 个接口为强类型范围，核对方法名、参数顺序、分页方式和响应结构。
`wdt.SourceVersion` 对应 PHP、Python 和 C# 官方包的目录日期 `2026-12-11`。
Java 使用本地 `java/WdtSDK` 源码目录。

| 来源 | 去重接口数 | 识别依据 |
| --- | ---: | --- |
| 官方 PHP | 594 | `call`、`pageCall` |
| 官方 Python | 594 | `call`、`page_call` |
| 官方 C# | 597 | `Api` 声明，剔除本地扩展示例 `testadd` |
| 官方 Java | 592 | `@Api` 声明及 `paged` 属性 |
| 旧 PHP 封装 | 68 | `src/Api` 中的调用 |

190 个接口中，169 个在四种官方 SDK 中都有记录，11 个在部分 SDK 中有记录，10 个仅见于文档。
其余 424 个方法见[通用调用列表](api.md#其他-sdk-方法)。

使用下列命令只读比对五份本地源码和仓库中的方法名、分页方式及来源记录。

```sh
make check-sources SDK_SOURCE="$HOME/Downloads" LEGACY_PHP="../wangdian-sdk-php"
```

字段说明依据官方参数表整理，示例独有的字段参考同名字段和业务语义补注。
本次离线验证另使用了 188 份整理后的请求样例和 188 份成功响应样例。
[常规测试](../catalog_test.go)使用合成数据逐个核对方法名、分页参数和请求参数个数。

## 旧 PHP 封装迁移

旧封装的 68 个方法中有 64 个可从[接口索引](api.md)直接定位到强类型方法。其余 4 个按下面的示例调用，
`params` 为业务参数对象，`page` 为 `wdt.Pager`。

```go
// 服务器时间
client.Call(ctx, "system.Core.now")

// 库存计算
client.Call(ctx, "sales.StockSync.calcStockWithAuth", apiGoodsID, forceSync)

// 库存查询
client.PageCall(ctx, "wms.StockSpec.queryAll", page, params)

// 销售统计
const salesStats = "statistic.StatSalesStatistic.statSalesBySpecShopWarehouse"
client.PageCall(ctx, salesStats, page, params)
```

## 参数表与示例差异

- 退货物流包裹查询 `wms.stockin.Refund.returnLogisticsPackageQuery` 按请求示例发送
  `startTime`、`endTime`。如需参数表中的 `start_time`、`end_time`，可用 `PageCall` 自定义参数。
- 原始单推送示例中的 `refund_amount` 为空，已完成订单推送示例缺少 `order_price`。
  Go 方法按参数表将两项作为必填十进制值。布尔和整数标记也按参数表传递。
- `wms.outer.OuterOut.createOrder` 与
  `setting.strategy.VirtualWarehouse.reserveExtractAdd` 缺少可用的成功响应示例，
  可通过 `resp.Raw` 核对实际返回。

[catalog]: https://open.wangdian.cn/qjb/open/apidoc
