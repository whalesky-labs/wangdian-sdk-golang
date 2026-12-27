package wangdian

import "github.com/whalesky-labs/wangdian-sdk-golang/internal/api"

// ValidationError identifies an invalid option, credential or argument before sending.
type ValidationError = api.ValidationError

// APIError reports an ERP business error and retains the original response.
type APIError = api.APIError

// HTTPError reports a non-2xx status without the signed URL.
type HTTPError = api.HTTPError

// TransportError wraps a network or response read failure.
type TransportError = api.TransportError

// DecodeError retains the cause and raw response when decoding fails.
type DecodeError = api.DecodeError
