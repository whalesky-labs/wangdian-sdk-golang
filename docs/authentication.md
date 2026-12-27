# 卖家凭据与多商户接入

[返回首页](../README.md) · [完整店铺查询示例](../README.md#查询店铺) · [错误处理](errors.md)

## 绑定卖家

`wdt.NewClient(sid, key, appSecret)` 绑定一个卖家。`sid` 是卖家账号，`key` 是应用标识，
`appSecret` 传入完整的 `secret:salt`。客户端按第一个冒号拆分密钥，签名使用 `secret`，
查询参数携带 `salt`。同一卖家下的店铺通过业务字段 `ShopNo` 筛选。

| 调用 | 适用场景 |
| --- | --- |
| `wdt.NewClient(sid, key, appSecret)` | 正式环境 |
| `wdt.WithBaseURL(wdt.SandboxURL)` | 使用测试环境对应的凭据 |
| `wdt.WithBaseURL(address)` | 自定义网关，SDK 自动补齐末尾的 `/openapi` |

## 切换卖家

同一应用服务多个卖家时，在初始化时启用多商户模式。下面的函数返回另一个卖家专用的客户端。

```go
func sellerClient(sid, otherSID, key, appSecret string) (*wdt.Client, error) {
    client, err := wdt.NewClient(sid, key, appSecret, wdt.WithMultiTenant(true))
    if err != nil {
        return nil, err
    }
    return client.ForSeller(otherSID)
}
```

`ForSeller` 复用应用凭据和请求设置，两个客户端可同时发起请求。不同应用分别用各自的凭据调用 `NewClient`。
多商户模式下，标准 HTTP 传输使用 HTTP/1.1 短连接。自定义 `RoundTripper` 需要处理 `Request.Close`。
[订单示例](../examples/order/main.go)演示了切换卖家后按店铺查询。

## 核对签名

- 时间戳使用从北京时间 2012 年 1 月 1 日零点起的秒数。
- 普通方法的业务参数按位置组成 JSON 数组。分页方法额外将 `page_no`、`page_size` 和 `calc_total` 写入查询参数。
- 签名使用 URL 转义前的参数值和实际发送的 JSON 字节。自定义传输层重新编码请求体会影响验签。

[官方接口规范][protocol] · [官方签名算法][sign] · [签名实现](../internal/signature/sign.go)

[protocol]: https://open.wangdian.cn/qjb/open/guide?path=qjbguide_jkgf
[sign]: https://open.wangdian.cn/qjb/open/guide?path=qjbguide_signsf
