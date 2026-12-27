// Package api supplies the common transport for the generated services.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/whalesky-labs/wangdian-sdk-golang/internal/signature"
	"github.com/whalesky-labs/wangdian-sdk-golang/types"
)

const (
	// ERP counts seconds from 2012-01-01 00:00:00 UTC+8.
	erpEpoch      = 1325347200
	ProductionURL = "https://wdt.wangdian.cn/openapi"
	SandboxURL    = "http://47.92.239.46/openapi"
	maxResponse   = 64 << 20
)

type config struct {
	baseURL string
	http    *http.Client
	timeout time.Duration
	multi   bool
	retries int
}

type Option func(*config) error

func WithBaseURL(address string) Option {
	return func(c *config) error {
		c.baseURL = address
		return nil
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(c *config) error {
		if client == nil {
			return &ValidationError{Field: "httpClient", Message: "nil HTTP client"}
		}
		c.http = client
		return nil
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *config) error {
		if timeout <= 0 {
			return &ValidationError{Field: "timeout", Message: "timeout must be positive"}
		}
		c.timeout = timeout
		return nil
	}
}

func WithMultiTenant(enabled bool) Option {
	return func(c *config) error {
		c.multi = enabled
		return nil
	}
}

func WithRateLimitRetries(n int) Option {
	return func(c *config) error {
		if n < 0 {
			return &ValidationError{Field: "retries", Message: "negative retry count"}
		}
		c.retries = n
		return nil
	}
}

type Client struct {
	sid, key, secret, salt string
	endpoint               string
	http                   *http.Client
	multi                  bool
	retries                int
}

func New(sid, key, appSecret string, opts ...Option) (*Client, error) {
	secret, salt, _ := strings.Cut(appSecret, ":")
	switch {
	case strings.TrimSpace(sid) == "":
		return nil, &ValidationError{Field: "sid", Message: "empty sid"}
	case strings.TrimSpace(key) == "":
		return nil, &ValidationError{Field: "appKey", Message: "empty appkey"}
	case strings.TrimSpace(secret) == "" || strings.TrimSpace(salt) == "":
		return nil, &ValidationError{Field: "appSecret", Message: "secret:salt required"}
	}
	cfg := config{baseURL: ProductionURL, http: &http.Client{}}
	for _, opt := range opts {
		if opt != nil {
			if err := opt(&cfg); err != nil {
				return nil, err
			}
		}
	}
	u, err := url.Parse(cfg.baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, &ValidationError{Field: "baseURL", Message: "invalid base URL"}
	}
	endpoint := strings.TrimRight(u.String(), "/")
	if !strings.HasSuffix(endpoint, "/openapi") {
		endpoint += "/openapi"
	}
	client := &http.Client{
		Transport:     cfg.http.Transport,
		Timeout:       cfg.http.Timeout,
		Jar:           cfg.http.Jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	if cfg.timeout > 0 {
		client.Timeout = cfg.timeout
	}
	if client.Timeout == 0 {
		client.Timeout = 30 * time.Second
	}
	if cfg.multi {
		client = multiTenantClient(client)
	}
	return &Client{
		sid: sid, key: key, secret: secret, salt: salt,
		endpoint: endpoint, http: client, multi: cfg.multi, retries: cfg.retries,
	}, nil
}

// Connection: close applies to HTTP/1.1. Avoid multiplexing different sellers
// over HTTP/2, without changing the caller's transport.
func multiTenantClient(client *http.Client) *http.Client {
	transport := client.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	base, ok := transport.(*http.Transport)
	if !ok {
		return client
	}
	h1 := base.Clone()
	h1.Protocols = new(http.Protocols)
	h1.Protocols.SetHTTP1(true)
	h1.DisableKeepAlives = true
	result := *client
	result.Transport = h1
	return &result
}

// ForSeller binds a separate immutable account.
func (c *Client) ForSeller(sid string) (*Client, error) {
	if strings.TrimSpace(sid) == "" {
		return nil, &ValidationError{Field: "sid", Message: "empty sid"}
	}
	next := *c
	next.sid = sid
	if !next.multi {
		next.http = multiTenantClient(c.http)
		next.multi = true
	}
	return &next, nil
}

func (c *Client) send(ctx context.Context, params url.Values, body []byte) ([]byte, error) {
	params.Set("timestamp", strconv.FormatInt(time.Now().Unix()-erpEpoch, 10))
	params.Set("sign", signature.Sign(params, body, c.secret))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+"?"+params.Encode(), bytes.NewReader(body))
	if err != nil {
		return nil, &ValidationError{Field: "request", Message: "invalid request"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Close = c.multi
	resp, err := c.http.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, &TransportError{Cause: err}
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPError{StatusCode: resp.StatusCode}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return nil, &TransportError{Cause: err}
	}
	if len(data) > maxResponse {
		return nil, errors.New("wangdian: response exceeds 64 MiB")
	}
	return data, nil
}

func Call[T any](ctx context.Context, c *Client, method string, pager *types.Pager, args ...any) (*types.Response[T], error) {
	switch {
	case ctx == nil:
		return nil, &ValidationError{Field: "context", Message: "context required"}
	case c == nil:
		return nil, &ValidationError{Field: "client", Message: "client required"}
	case strings.TrimSpace(method) == "":
		return nil, &ValidationError{Field: "method", Message: "method required"}
	}
	params := url.Values{"sid": {c.sid}, "key": {c.key}, "salt": {c.salt}, "method": {method}, "v": {"1.0"}}
	if pager != nil {
		if pager.PageSize <= 0 {
			return nil, &ValidationError{Field: "page_size", Message: "page size must be positive"}
		}
		if pager.PageNo < 0 {
			return nil, &ValidationError{Field: "page_no", Message: "page number must be nonnegative"}
		}
		params.Set("page_no", strconv.Itoa(pager.PageNo))
		params.Set("page_size", strconv.Itoa(pager.PageSize))
		params.Set("calc_total", "0")
		if pager.CalcTotal {
			params.Set("calc_total", "1")
		}
	}
	if args == nil {
		args = []any{}
	}
	body, err := json.Marshal(args)
	if err != nil {
		return nil, &ValidationError{Field: "args", Message: "encode arguments", Cause: err}
	}
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		raw, err := c.send(ctx, params, body)
		if err != nil {
			return nil, err
		}
		result, err := decode[T](raw, method)
		var business *APIError
		if attempt >= c.retries || !errors.As(err, &business) || !throttled(business) {
			return result, err
		}
		// The ERP error guide specifies a 5–10 minute pause for these limits.
		delay := 5 * time.Minute << min(attempt, 1)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
}

func throttled(e *APIError) bool {
	return e.Status == 100 && (strings.Contains(e.Message, "超过每分钟最大调用频率限制") || strings.Contains(e.Message, "超过每分钟最大并发次数限制"))
}
