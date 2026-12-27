package wangdian

import (
	"net/http"
	"time"

	"github.com/whalesky-labs/wangdian-sdk-golang/internal/api"
)

// Option configures a client during construction.
type Option = api.Option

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
