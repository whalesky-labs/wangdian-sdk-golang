// Package wangdian provides a Go client for 旺店通 ERP 旗舰版 OpenAPI.
//
// Create a [Client] with [NewClient] and reuse it for a seller. Use
// [WithMultiTenant] and [Client.ForSeller] for applications serving multiple
// sellers. Each service accepts a context and a typed request. Paged methods
// also take a zero-based [Pager]. Use [Ptr] for optional zero or false values.
//
// [Client.Call], [Client.PageCall] and [Client.CallEx] support positional
// arguments for other methods and script extensions.
//
//go:generate go run ./cmd/sdkgen
package wangdian
