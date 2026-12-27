package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/whalesky-labs/wangdian-sdk-golang/types"
)

func decode[T any](raw []byte, method string) (*types.Response[T], error) {
	var envelope struct {
		Status    *json.Number    `json:"status"`
		ErrorInfo types.Raw       `json:"error_info"`
		Message   types.Text      `json:"message"`
		Data      json.RawMessage `json:"data"`
		Total     *types.Int64    `json:"total"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, &DecodeError{err, raw}
	}
	if envelope.Status == nil {
		return nil, &DecodeError{errors.New("missing status"), raw}
	}
	status, err := strconv.Atoi(envelope.Status.String())
	if err != nil {
		return nil, &DecodeError{errors.New("invalid status"), raw}
	}
	if status != 0 {
		return nil, &APIError{Method: method, Status: status, Message: string(envelope.Message), Raw: raw}
	}
	result := &types.Response[T]{Raw: raw, Message: string(envelope.Message), Total: envelope.Total, ErrorInfo: envelope.ErrorInfo}
	if len(envelope.Data) == 0 {
		return result, nil
	}
	if err := json.Unmarshal(envelope.Data, &result.Data); err != nil {
		return nil, &DecodeError{err, raw}
	}
	if result.Total == nil && bytes.HasPrefix(envelope.Data, []byte("{")) {
		var counts struct {
			Count *types.Int64 `json:"total_count"`
			Total *types.Int64 `json:"total"`
		}
		if err := json.Unmarshal(envelope.Data, &counts); err == nil {
			result.Total = counts.Count
			if result.Total == nil {
				result.Total = counts.Total
			}
		}
	}
	return result, nil
}
