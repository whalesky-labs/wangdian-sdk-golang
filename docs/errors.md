# 错误处理

[返回首页](../README.md) · [接入指南](../README.md#接入指南) · [官方错误码][errors]

## 定位失败环节

用 `errors.Is` 判断上下文取消和超时，用 `errors.As` 获取具体错误。下面的函数接收任意 SDK 调用返回的 `error`。

```go
func describe(err error) string {
    var invalid *wdt.ValidationError
    var business *wdt.APIError
    var status *wdt.HTTPError
    var transport *wdt.TransportError
    var decode *wdt.DecodeError
    switch {
    case err == nil:
        return "成功"
    case errors.Is(err, context.Canceled):
        return "调用已取消"
    case errors.Is(err, context.DeadlineExceeded):
        return "调用超时"
    case errors.As(err, &invalid):
        return fmt.Sprintf("请检查参数 %s", invalid.Field)
    case errors.As(err, &business):
        return fmt.Sprintf("%s 业务码 %d", business.Method, business.Status)
    case errors.As(err, &status):
        return fmt.Sprintf("HTTP %d", status.StatusCode)
    case errors.As(err, &transport):
        return "网络请求或读取响应失败"
    case errors.As(err, &decode):
        return "无法解析响应"
    default:
        return err.Error()
    }
}
```

示例依赖标准库 `context`、`errors`、`fmt` 和别名为 `wdt` 的 SDK 根包。

`ValidationError.Field` 指向配置或参数名，例如 `appSecret`、`page_size`、`page_no`、`script`。
业务参数编码失败时为 `args`，可继续使用 `errors.As` 提取底层 `json.MarshalerError`。

`APIError.Message` 提供 ERP 的业务提示。`APIError.Raw` 和 `DecodeError.Raw` 保留响应原文，
排查字段类型时可在本地查看。响应可能包含订单和收件信息。

## 限流与超时

默认重试次数为零。启用 `wdt.WithRateLimitRetries(n)` 后，SDK 仅在业务码为 100 且消息包含
“超过每分钟最大调用频率限制”或“超过每分钟最大并发次数限制”时重试。
首次等待 5 分钟，后续每次等待 10 分钟。`n` 表示初次请求之后最多再请求的次数。

`WithTimeout` 约束单次 HTTP 请求，默认 30 秒。`context` 的截止时间覆盖所有请求和等待。
例如设置 15 秒的上下文超时时间时，第一次限流等待期间就可能返回 `context.DeadlineExceeded`。

[errors]: https://open.wangdian.cn/qjb/open/guide?path=qjbguide_cwmsm
