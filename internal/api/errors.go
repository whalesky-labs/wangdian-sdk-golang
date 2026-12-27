package api

import "fmt"

// APIError reports an ERP application error, even with HTTP status 200.
type APIError struct {
	Method  string
	Status  int
	Message string
	Raw     []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("wangdian %s: status %d: %s", e.Method, e.Status, e.Message)
}

// HTTPError reports a non-2xx HTTP response without exposing the signed URL.
type HTTPError struct{ StatusCode int }

func (e *HTTPError) Error() string { return fmt.Sprintf("wangdian: HTTP %d", e.StatusCode) }

// TransportError retains the underlying cause for errors.Is/As.
type TransportError struct{ Cause error }

func (e *TransportError) Error() string { return "wangdian: request failed" }
func (e *TransportError) Unwrap() error { return e.Cause }

// DecodeError includes the response for diagnostics or alternate decoding.
type DecodeError struct {
	Cause error
	Raw   []byte
}

func (e *DecodeError) Error() string { return "wangdian: invalid response: " + e.Cause.Error() }
func (e *DecodeError) Unwrap() error { return e.Cause }
