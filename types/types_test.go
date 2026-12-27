package types_test

import (
	"encoding/json"
	"testing"

	"github.com/whalesky-labs/wangdian-sdk-golang/types"
)

func TestERPScalars(t *testing.T) {
	var values struct {
		Amount types.Decimal
		ID     types.Text
		Count  types.Int64
		Flag   types.Bool
	}
	for _, body := range []string{
		`{"amount":"1234567890123456.1200","id":9007199254740993,"count":"17","flag":"1"}`,
		`{"amount":1234567890123456.1200,"id":"9007199254740993","count":17,"flag":true}`,
	} {
		if err := json.Unmarshal([]byte(body), &values); err != nil {
			t.Fatal(err)
		}
		amount, err := json.Marshal(values.Amount)
		if err != nil || string(amount) != "1234567890123456.1200" || values.ID != "9007199254740993" || values.Count != 17 || !values.Flag {
			t.Fatalf("unexpected values: %+v, %v", values, err)
		}
	}
	for _, body := range []string{`{"amount":"NaN"}`, `{"count":1.2}`, `{"id":{}}`, `{"flag":2}`} {
		if err := json.Unmarshal([]byte(body), &values); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
}
