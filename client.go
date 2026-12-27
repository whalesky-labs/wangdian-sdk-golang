package wangdian

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/whalesky-labs/wangdian-sdk-golang/internal/api"
	"github.com/whalesky-labs/wangdian-sdk-golang/types"
)

// SourceVersion identifies the dated official PHP, Python and C# SDK snapshots.
const SourceVersion = api.SourceVersion

const (
	ProductionURL = api.ProductionURL
	SandboxURL    = api.SandboxURL
)

type (
	Pager       = types.Pager
	Decimal     = types.Decimal
	RawResponse = types.Response[json.RawMessage]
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
		return nil, &ValidationError{Field: "script", Message: "script name required"}
	}
	return c.Call(ctx, "system.ScriptExtension.call", append([]any{script}, args...)...)
}
