// Package signature implements the ERP flagship OpenAPI signing protocol.
package signature

import (
	"crypto/md5"
	"encoding/hex"
	"io"
	"net/url"
	"sort"
)

// Sign includes the exact POST bytes under the virtual key body. Query values
// are signed before URL escaping. Each parameter has exactly one value.
func Sign(params url.Values, body []byte, secret string) string {
	keys := []string{"body"}
	for k := range params {
		if k != "sign" && k != "body" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	h := md5.New()
	io.WriteString(h, secret)
	for _, k := range keys {
		io.WriteString(h, k)
		if k == "body" {
			h.Write(body)
		} else {
			io.WriteString(h, params.Get(k))
		}
	}
	io.WriteString(h, secret)
	return hex.EncodeToString(h.Sum(nil))
}
