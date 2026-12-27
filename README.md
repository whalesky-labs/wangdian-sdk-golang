# wangdian-sdk-golang

旺店通 ERP 旗舰版 OpenAPI 的 Go SDK。使用 Go 1.24 或更高版本，仅依赖标准库。

[接口索引](docs/api.md) 包含 10 个业务模块、190 个公开接口的 Go 方法及对应官网链接，其中 101 个分页查询、89 个普通调用。另有 424 个方法仅见于官方 SDK，索引中标明了各语言 SDK 和旧版 PHP 封装的调用方式，可通过通用方法调用。

## 安装与试运行

```sh
go get github.com/whalesky-labs/wangdian-sdk-golang@main
```

在仓库根目录运行 `go run ./examples/quickstart`，程序会启动本地模拟服务并输出 `S001 演示店铺`。

## 查询店铺

下面的程序默认访问正式环境。`WDT_SID` 为卖家账号，`WDT_APP_KEY` 为应用 Key，`WDT_APP_SECRET` 为完整的 `secret:salt`。测试环境可在创建客户端时传入 `wdt.WithBaseURL(wdt.SandboxURL)`。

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
        os.Getenv("WDT_SID"), os.Getenv("WDT_APP_KEY"), os.Getenv("WDT_APP_SECRET"),
    )
    if err != nil {
        log.Fatal(err)
    }
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    page := wdt.Pager{PageNo: 0, PageSize: 30, CalcTotal: true}
    resp, err := client.Setting.ShopQueryShop(ctx, setting.ShopQueryShopRequest{}, page)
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

页码从 0 开始。分页参数参与 URL 签名，业务参数按位置编码为 JSON 数组。`Total` 依次读取顶层 `total`、`data.total_count` 和 `data.total`。服务端省略总数时，该指针为 `nil`。

## 业务请求与响应

在索引中按接口名或中文用途查找方法。例如 `sales.RawTrade.searchSelfOrder` 对应 `client.Sales.RawTradeSearchSelfOrder`，请求类型来自 `services/sales`，订单列表位于 `resp.Data.Order`。

- 可选整数和布尔值使用指针。`wdt.Ptr(int64(0))`、`wdt.Ptr(false)` 显式发送零值，`nil` 省略该字段。
- 金额、重量和数量中的十进制字段使用 `wdt.Decimal`。例如 `Weight: "1.20"` 会发送 JSON 数字 `1.20`。必填金额需要明确传值，零金额填写 `"0"`。
- 响应中的 `types.Text` 和 `types.Int64` 兼容字符串及数字形式的编号。`resp.Raw` 保留原始响应，`resp.ErrorInfo` 提供顶层 `error_info`。缺少明确数据结构的接口使用 `types.Raw` 保存 `data`。
- `sales.RawTrade.pushSelf` 和 `pushSelf2` 的 `DiscountList` 为 `nil` 时发送三个参数，传入空切片会显式发送第四个参数 `[]`。

## 通用调用

每个实参对应一个位置。单个列表作为一个实参传入，SDK 自动添加最外层数组。以下片段分别展示普通调用、分页调用和脚本扩展。

```go
now, err := client.Call(ctx, "system.Core.now")
shops, err := client.PageCall(ctx, "setting.Shop.queryShop", page, map[string]any{"shop_no": "S001"})
result, err := client.CallEx(ctx, "my_script", "S001", []int{1, 2})
```

通用方法返回 `*wdt.RawResponse` 和 `error`，成功时可用 `json.Unmarshal(resp.Data, &target)` 解码业务数据。`CallEx` 调用 `system.ScriptExtension.call`，第一个位置为脚本名称。

## 客户端与错误处理

客户端可并发复用。多商户应用在创建时使用 `wdt.WithMultiTenant(true)`，再通过 `other, err := client.ForSeller(otherSID)` 绑定其他卖家。标准 HTTP 传输在该模式下使用 HTTP/1.1 短连接。自定义 `RoundTripper` 需要处理 `Request.Close`。

`WithHTTPClient` 可注入 HTTP 客户端，`WithTimeout` 设置单次请求超时，默认 30 秒。SDK 禁止自动跳转，响应上限为 64 MiB。可通过 `errors.As` 判断错误类型。

| 错误类型 | 可读取的信息 |
| --- | --- |
| `*wdt.APIError` | `Method`、业务码 `Status`、`Message` 和原始响应 `Raw` |
| `*wdt.HTTPError` | HTTP 状态码 `StatusCode` |
| `*wdt.TransportError` | 底层传输错误，支持 `errors.Is` |
| `*wdt.DecodeError` | 解码原因和原始响应 `Raw` |

默认重试次数为零。`WithRateLimitRetries(n)` 只处理业务码 100 且明确提示每分钟频率或并发超限的响应，首次等待 5 分钟，后续每次等待 10 分钟。`context` 可终止请求和等待。

## 接口校验与维护

以[旗舰版接口目录](https://open.wangdian.cn/qjb/open/apidoc)、[接口规范](https://open.wangdian.cn/qjb/open/guide?path=qjbguide_jkgf)、[签名算法](https://open.wangdian.cn/qjb/open/guide?path=qjbguide_signsf)和[错误码说明](https://open.wangdian.cn/qjb/open/guide?path=qjbguide_cwmsm)为依据，交叉核对 PHP、Python、C#、Java SDK 与既有 PHP 封装。索引中的调用方式表示各版本源码的声明或调用示例，实际权限由应用授权决定。

官网参数表和示例有几处差异。

- `wms.stockin.Refund.returnLogisticsPackageQuery` 的参数表使用 `start_time`、`end_time`，Go 方法按官网请求示例发送 `startTime`、`endTime`。如需下划线形式，可用 `PageCall` 传入自定义参数。
- 原始单推送示例中的 `refund_amount` 为空，已完成订单推送示例缺少 `order_price`。Go 方法按参数表将这两项作为必填十进制值。布尔和整数标记也按表中类型传递。
- `wms.outer.OuterOut.createOrder` 和 `setting.strategy.VirtualWarehouse.reserveExtractAdd` 缺少可用的成功响应示例，接入时可通过 `resp.Raw` 核对实际返回。

更新 [catalog.json](cmd/sdkgen/catalog.json) 和 [sources.csv](cmd/sdkgen/sources.csv) 后，在根目录重新生成并验证。`args` 按报文位置排列，`?` 标记可选标量，单元素数组描述列表项，`result` 描述 `data`。

```sh
go generate .
go test -race ./...
go vet ./...
```
