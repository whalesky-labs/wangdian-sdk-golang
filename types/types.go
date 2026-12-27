// Package types provides shared wire types for flagship ERP services.
package types

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
)

// Pager starts at page zero. CalcTotal requests the matching record count.
type Pager struct {
	PageSize  int
	PageNo    int
	CalcTotal bool
}

// Response preserves the complete JSON even when the endpoint has extra fields.
// Total is nil if no count was returned, and can point to zero for an empty page.
type Response[T any] struct {
	Status    int    `json:"status"`
	Message   string `json:"message"`
	Data      T      `json:"data"`
	Total     *Int64 `json:"total,omitempty"`
	ErrorInfo Raw    `json:"error_info,omitempty"`
	Raw       []byte `json:"-"`
}

// Text accepts ERP strings as well as numeric identifiers without a float64 conversion.
type Text string

func (s *Text) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, []byte("null")) {
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, (*string)(s))
	}
	if !json.Valid(b) || len(b) == 0 || !bytes.ContainsAny(b[:1], "-0123456789tf") {
		return errors.New("expected a scalar")
	}
	*s = Text(b)
	return nil
}

// Decimal stores the exact base-10 representation, including trailing zeros.
// It accepts quoted and unquoted amounts and sends JSON numbers.
type Decimal string

func (d Decimal) MarshalJSON() ([]byte, error) {
	if d == "" {
		return nil, errors.New("empty decimal")
	}
	return json.Marshal(json.Number(d))
}

func (d *Decimal) UnmarshalJSON(b []byte) error {
	var t Text
	if err := json.Unmarshal(b, &t); err != nil {
		return err
	}
	if t != "" {
		if _, err := Decimal(t).MarshalJSON(); err != nil {
			return errors.New("invalid decimal")
		}
	}
	*d = Decimal(t)
	return nil
}

// Int64 accepts integers in either JSON number or quoted form.
type Int64 int64

func (n *Int64) UnmarshalJSON(b []byte) error {
	var t Text
	if err := json.Unmarshal(b, &t); err != nil {
		return err
	}
	if t == "" {
		*n = 0
		return nil
	}
	v, err := strconv.ParseInt(string(t), 10, 64)
	if err != nil {
		return errors.New("invalid integer")
	}
	*n = Int64(v)
	return nil
}

// Bool handles both JSON booleans and ERP flags encoded as 0 or 1.
type Bool bool

func (v *Bool) UnmarshalJSON(b []byte) error {
	var t Text
	if err := json.Unmarshal(b, &t); err != nil {
		return err
	}
	switch t {
	case "true", "1", "True", "TRUE":
		*v = true
	case "false", "0", "False", "FALSE", "":
		*v = false
	default:
		return errors.New("invalid boolean flag")
	}
	return nil
}

// Raw preserves endpoint-specific data with no published schema.
type Raw = json.RawMessage
