// Package wangdian implements the 旺店通 ERP 旗舰版 OpenAPI client.
//
//go:generate go run ./cmd/sdkgen
package wangdian

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/whalesky-labs/wangdian-sdk-golang/internal/api"
	"github.com/whalesky-labs/wangdian-sdk-golang/types"
)

const (
	ProductionURL = api.ProductionURL
	SandboxURL    = api.SandboxURL
)

type (
	Option         = api.Option
	Pager          = types.Pager
	Decimal        = types.Decimal
	APIError       = api.APIError
	HTTPError      = api.HTTPError
	TransportError = api.TransportError
	DecodeError    = api.DecodeError
	RawResponse    = types.Response[json.RawMessage]
)

// Ptr marks a numeric or boolean option as present even when zero or false.
func Ptr[T any](v T) *T { return &v }

// NewClient binds one seller. appSecret must have the form secret:salt.
func NewClient(sid, key, appSecret string, opts ...Option) (*Client, error) {
	c, err := api.New(sid, key, appSecret, opts...)
	if err != nil {
		return nil, err
	}
	return bind(c), nil
}

// ForSeller uses the same application credentials in multi-tenant mode for another seller.
// Use WithMultiTenant(true) when creating the original client on a shared host.
func (c *Client) ForSeller(sid string) (*Client, error) {
	next, err := c.core.ForSeller(sid)
	if err != nil {
		return nil, err
	}
	return bind(next), nil
}

// WithBaseURL accepts a gateway with or without the final /openapi path.
func WithBaseURL(address string) Option { return api.WithBaseURL(address) }

// WithHTTPClient shares the provided transport, timeout and cookie jar. Redirects are disabled.
func WithHTTPClient(client *http.Client) Option { return api.WithHTTPClient(client) }

// WithTimeout sets the per-attempt timeout. The default is 30 seconds.
func WithTimeout(timeout time.Duration) Option { return api.WithTimeout(timeout) }

// WithMultiTenant closes each connection as required for shared ERP hosts.
func WithMultiTenant(enabled bool) Option { return api.WithMultiTenant(enabled) }

// WithRateLimitRetries retries explicit ERP rate limits after 5 minutes, then 10 minutes.
func WithRateLimitRetries(n int) Option { return api.WithRateLimitRetries(n) }

// Call sends positional arguments. A single list is one argument, not the outer array.
func (c *Client) Call(ctx context.Context, method string, args ...any) (*RawResponse, error) {
	return api.Call[json.RawMessage](ctx, c.core, method, nil, args...)
}

// PageCall places pagination in the signed query string.
func (c *Client) PageCall(ctx context.Context, method string, pager Pager, args ...any) (*RawResponse, error) {
	return api.Call[json.RawMessage](ctx, c.core, method, &pager, args...)
}

// CallEx invokes a named ERP script extension.
func (c *Client) CallEx(ctx context.Context, script string, args ...any) (*RawResponse, error) {
	if strings.TrimSpace(script) == "" {
		return nil, errors.New("wangdian: script name required")
	}
	return c.Call(ctx, "system.ScriptExtension.call", append([]any{script}, args...)...)
}
