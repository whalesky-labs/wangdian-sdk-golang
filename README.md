<!-- markdownlint-configure-file
{"MD033":{"allowed_elements":["h1","p","a","img","br"]}}
-->
<h1 align="center">
  <a href="https://github.com/whalesky-labs">
    <img src="https://avatars.githubusercontent.com/u/277389313?s=200&amp;v=4"
         width="128" height="128" alt="whalesky-labs">
  </a>
  <br>
  旺店通 ERP 旗舰版 Go SDK
</h1>

<p align="center">
  由 <a href="https://github.com/whalesky-labs">whalesky-labs</a> 维护
  · 多商户接入、订单、库存与售后
</p>

<p align="center">
  <a href="https://github.com/whalesky-labs/wangdian-sdk-golang/actions/workflows/ci.yml">
    <img src="https://github.com/whalesky-labs/wangdian-sdk-golang/actions/workflows/ci.yml/badge.svg?branch=main"
         alt="main 分支 CI">
  </a>
  <a href="https://github.com/whalesky-labs/wangdian-sdk-golang/releases/latest">
    <img src="https://img.shields.io/github/v/release/whalesky-labs/wangdian-sdk-golang"
         alt="最新版本">
  </a>
  <a href="https://pkg.go.dev/github.com/whalesky-labs/wangdian-sdk-golang">
    <img src="https://pkg.go.dev/badge/github.com/whalesky-labs/wangdian-sdk-golang.svg"
         alt="Go Reference">
  </a>
  <a href="go.mod">
    <img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&amp;logoColor=white"
         alt="Go 1.24 及以上">
  </a>
  <a href="docs/api.md">
    <img src="https://img.shields.io/badge/OpenAPI-v1.0-111827"
         alt="旺店通旗舰版 OpenAPI v1.0">
  </a>
  <a href="LICENSE">
    <img src="https://img.shields.io/badge/License-MIT-0F766E" alt="MIT 许可证">
  </a>
</p>

<p align="center">
  <a href="#快速开始">快速开始</a> ·
  <a href="#安装">安装</a> ·
  <a href="#常用接口">常用接口</a> ·
  <a href="docs/api.md">接口索引</a> ·
  <a href="#接入指南">接入指南</a> ·
  <a href="#从-php-sdk-迁移">从 PHP SDK 迁移</a> ·
  <a href="docs/verification.md">接口核对</a> ·
  <a href="CONTRIBUTING.md#发布流程">发布流程</a> ·
  <a href="CHANGELOG.md">变更记录</a>
</p>

`wangdian-sdk-golang` 提供 **10 个业务模块、190 个强类型方法**，覆盖订单、商品、采购、仓储和售后等场景。
SDK 仅依赖 Go 标准库，负责请求签名、分页参数编码和响应解析。

[接口索引](docs/api.md) 收录了 101 个分页方法和 89 个普通方法，另列出 424 个可通过通用方法调用的接口。

## 快速开始

使用 **Go 1.24 或更高版本**，在仓库根目录运行离线示例。示例通过本地 HTTP 服务模拟店铺查询，无需应用凭据。

```sh
go run ./examples/quickstart
```

示例输出店铺编号和名称。[查看示例源码](examples/quickstart/main.go)

```text
S001 演示店铺
```

运行[订单示例](examples/order/main.go)，查看切换卖家、按店铺翻页查询和保留长订单号的用法。

```sh
go run ./examples/order
```

```text
订单总数 2
原始单号 00001234
原始单号 9007199254740993
```

## 安装

在使用 Go Modules 的应用项目中运行以下命令。要固定版本，可将 `@latest` 换成 `@v0.1.0`。

```sh
go get github.com/whalesky-labs/wangdian-sdk-golang@latest
```

### 查询店铺

示例程序从环境变量读取卖家账号和应用凭据。

| 环境变量 | 用途 |
| --- | --- |
| `WDT_SID` | 标识要访问的卖家账号 |
| `WDT_APP_KEY` | 标识开放平台应用 |
| `WDT_APP_SECRET` | 用于签名的完整密钥，格式为 `secret:salt` |

客户端默认访问正式环境。使用测试环境时，在 `wdt.NewClient` 的第三个参数后添加
`wdt.WithBaseURL(wdt.SandboxURL)`。

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    wdt "github.com/whalesky-labs/wangdian-sdk-golang"
    "github.com/whalesky-labs/wangdian-sdk-golang/services/setting"
)

func main() {
    client, err := wdt.NewClient(
        os.Getenv("WDT_SID"),
        os.Getenv("WDT_APP_KEY"),
        os.Getenv("WDT_APP_SECRET"),
    )
    if err != nil {
        log.Fatal(err)
    }

    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    req := setting.ShopQueryShopRequest{}
    page := wdt.Pager{PageNo: 0, PageSize: 30, CalcTotal: true}
    resp, err := client.Setting.ShopQueryShop(ctx, req, page)
    if err != nil {
        log.Fatal(err)
    }
    if resp.Total != nil {
        fmt.Println("店铺总数", *resp.Total)
    }
    for _, shop := range resp.Data.Details {
        fmt.Println(shop.ShopNo, shop.ShopName)
    }
}
```

## 常用接口

在[完整接口索引](docs/api.md)中搜索官方接口名或中文用途，点击 Go 方法、请求或响应即可查看对应的源码定义。

每个接口的请求、响应和调用方法放在同一个文件中。例如店铺查询位于
[shop_query_shop_gen.go](services/setting/shop_query_shop_gen.go)。
各模块的 `service_gen.go` 只定义 `Service` 和构造函数 `New`。

| 业务场景 | 官方接口 | Go 方法 |
| --- | --- | --- |
| 店铺查询 | `setting.Shop.queryShop` | [Setting.ShopQueryShop](services/setting/shop_query_shop_gen.go) |
| 订单查询 | `sales.TradeQuery.queryWithDetail` | [Sales.TradeQueryQueryWithDetail](services/sales/trade_query_query_with_detail_gen.go) |
| 货品档案查询 | `goods.Goods.queryWithSpec` | [Goods.GoodsQueryWithSpec](services/goods/goods_query_with_spec_gen.go) |
| 库存查询 | `wms.StockSpec.search` | [WMS.StockSpecSearch](services/wms/stock_spec_search_gen.go) |
| 退换单查询 | `aftersales.refund.Refund.search` | [Aftersales.RefundRefundSearch](services/aftersales/refund_refund_search_gen.go) |

## 接入指南

### 多商户接入

同一卖家的并发请求可以复用一个 `Client`。同一应用服务多个卖家时，创建客户端时传入
`wdt.WithMultiTenant(true)`，再调用 `client.ForSeller(otherSID)` 获取另一个卖家的客户端。

凭据格式、网关和连接设置见[卖家凭据与多商户接入](docs/authentication.md)。

### 分页查询

页码从 0 开始，`PageSize` 必须大于 0。将 `CalcTotal` 设为 `true` 可请求总数。
SDK 将分页参数写入 URL 并参与签名，业务参数按位置编码为 JSON 数组。

`resp.Total` 依次读取 `total`、`data.total_count` 和 `data.total`。
服务端省略总数时，`resp.Total` 为 `nil`。返回总数为零时，`*resp.Total` 为 `0`。

### 请求参数与响应

- 可选整数和布尔值用指针表示。`nil` 省略字段，`wdt.Ptr(int64(0))` 和 `wdt.Ptr(false)` 显式传值。
- 金额、重量和数量中的十进制字段使用 `wdt.Decimal`。`Weight: "1.20"` 会发送 JSON 数字 `1.20`。
  必填金额为零时传入 `"0"`。
- `types.Text` 和 `types.Int64` 兼容数字及字符串形式的编号。
  `resp.Raw` 保留原始响应，`resp.ErrorInfo` 提供顶层 `error_info`。
- 缺少明确数据结构的接口使用 `types.Raw` 保存 `data`。业务数据结构见[公共类型](types/types.go)。

### 通用调用与脚本扩展

[其他 SDK 方法](docs/api.md#其他-sdk-方法)列出了通用接口的调用方式。
每个实参占一个位置，单个列表作为一个实参传入。SDK 自动添加最外层数组。

| 场景 | 调用示例 |
| --- | --- |
| 普通调用 | `client.Call(ctx, "system.Core.now")` |
| 分页查询 | `client.PageCall(ctx, "setting.Shop.queryShop", page, req)` |
| 脚本扩展 | `client.CallEx(ctx, "my_script", "S001", []int{1, 2})` |

`CallEx` 调用 `system.ScriptExtension.call`，第一个参数为脚本名称。
以上方法返回 `*wdt.RawResponse` 和 `error`。成功后可用 `json.Unmarshal(resp.Data, &target)` 解码。

### 错误处理

使用 `errors.As` 匹配错误类型。`errors.Is` 可判断上下文取消和超时。

| 错误类型 | 可读取的信息 |
| --- | --- |
| `*wdt.ValidationError` | 参数名 `Field`、说明 `Message` 和可选的底层原因 `Cause` |
| `*wdt.APIError` | 接口 `Method`、业务码 `Status`、消息 `Message` 和原始响应 `Raw` |
| `*wdt.HTTPError` | HTTP 状态码 `StatusCode` |
| `*wdt.TransportError` | 底层传输错误 `Cause` |
| `*wdt.DecodeError` | 解码原因 `Cause` 和原始响应 `Raw` |

单次请求默认超时 30 秒，可通过 `wdt.WithTimeout` 设置。客户端禁止自动跳转，响应上限为 64 MiB。

默认重试次数为零。`wdt.WithRateLimitRetries(n)` 仅对业务码 100 且明确提示每分钟频率或并发超限的响应重试。
首次等待 5 分钟，后续每次等待 10 分钟。取消 `context` 可终止请求和等待。
[查看错误处理示例](docs/errors.md)

## 从 PHP SDK 迁移

在[来源对照表](cmd/sdkgen/sources.csv)中按接口名搜索，`LegacyPHP` 列记录原有 PHP 封装的调用方式。
其中 64 个接口提供强类型方法，另有 [4 个通用调用示例](docs/verification.md#旧-php-封装迁移)。

| PHP 调用 | Go 调用 | 参数约定 |
| --- | --- | --- |
| `call` | `client.Call` | 在接口名后按顺序传入业务参数 |
| `pageCall` | `client.PageCall` | 接口名后先传 `wdt.Pager`，再传业务参数 |
| `callEx` | `client.CallEx` | 脚本名称在前，脚本参数在后 |

- 原始单查询 `sales.RawTrade.searchSelfOrder` 对应 `client.Sales.RawTradeSearchSelfOrder`，
  返回的订单列表位于 `resp.Data.Order`。
- 原始单推送 `sales.RawTrade.pushSelf` 和 `pushSelf2` 的 `DiscountList` 为 `nil` 时发送三个参数。
  传入空切片会显式发送第四个参数 `[]`。

## 接口来源与维护

接口定义来自[旗舰版接口目录][catalog]、[接口规范][protocol]、[签名算法][sign]和[错误码说明][errors]，
并与官方 PHP、Python、C#、Java SDK 及原有 PHP 封装交叉核对。接口权限以应用授权为准。

[接口核对记录](docs/verification.md)列出各 SDK 覆盖范围、字段来源和参数表与示例之间的差异。
项目原创代码采用 [MIT 许可证](LICENSE)，第三方材料的来源及许可说明见 [NOTICE](NOTICE)。

## 参与贡献

在仓库根目录运行以下命令，检查生成结果、依赖、格式、构建、竞态测试和离线示例。

```sh
make check-generated
make check
make example
make check-install
```

`make check-install` 在独立项目里导入本地 SDK 并运行店铺查询。
更新接口快照见[维护指南](CONTRIBUTING.md)，版本预演、标签和归档见[发布流程](CONTRIBUTING.md#发布流程)。

[catalog]: https://open.wangdian.cn/qjb/open/apidoc
[protocol]: https://open.wangdian.cn/qjb/open/guide?path=qjbguide_jkgf
[sign]: https://open.wangdian.cn/qjb/open/guide?path=qjbguide_signsf
[errors]: https://open.wangdian.cn/qjb/open/guide?path=qjbguide_cwmsm
