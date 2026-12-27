package wangdian_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	wdt "github.com/whalesky-labs/wangdian-sdk-golang"
	"github.com/whalesky-labs/wangdian-sdk-golang/internal/signature"
	"github.com/whalesky-labs/wangdian-sdk-golang/services/sales"
	"github.com/whalesky-labs/wangdian-sdk-golang/services/setting"
	"github.com/whalesky-labs/wangdian-sdk-golang/services/wms"
)

func newClient(t *testing.T, opts ...wdt.Option) *wdt.Client {
	t.Helper()
	c, err := wdt.NewClient("shop+A", "app", "secret:salt", opts...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func serverClient(t *testing.T, handler http.HandlerFunc, opts ...wdt.Option) *wdt.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return newClient(t, append(opts, wdt.WithBaseURL(server.URL+"/openapi/"))...)
}

func TestShopQuery(t *testing.T) {
	const payload = `{"status":"0","data":{"details":[{"shop_id":"9007199254740993","shop_no":1001}],"total_count":"1"},"other":true}`
	c := serverClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/openapi" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("unexpected HTTP request")
		}
		if string(body) != `[{"platform_id":0,"shop_no":"店铺+1"}]` {
			t.Errorf("body: %s", body)
		}
		q := r.URL.Query()
		for k, v := range map[string]string{"method": "setting.Shop.queryShop", "key": "app", "sid": "shop+A", "salt": "salt", "v": "1.0", "page_no": "0", "page_size": "30", "calc_total": "1"} {
			if q.Get(k) != v {
				t.Errorf("unexpected %s", k)
			}
		}
		stamp, err := strconv.ParseInt(q.Get("timestamp"), 10, 64)
		delta := time.Now().Unix() - 1325347200 - stamp
		if err != nil || delta < 0 || delta > 5 {
			t.Error("unexpected ERP timestamp")
		}
		if len(q) != 10 || q.Get("sign") != signature.Sign(q, body, "secret") {
			t.Error("invalid signed query")
		}
		io.WriteString(w, payload)
	})
	res, err := c.Setting.ShopQueryShop(t.Context(), setting.ShopQueryShopRequest{ShopNo: "店铺+1", PlatformID: wdt.Ptr(int64(0))}, wdt.Pager{PageSize: 30, CalcTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total == nil || *res.Total != 1 || string(res.Raw) != payload || len(res.Data.Details) != 1 {
		t.Fatal("invalid envelope")
	}
	shop := res.Data.Details[0]
	if shop.ShopID != 9007199254740993 || shop.ShopNo != "1001" {
		t.Fatal("invalid shop identifiers")
	}
}

func TestPositionalArguments(t *testing.T) {
	ctx := t.Context()
	var want string
	c := serverClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != want {
			t.Errorf("body: %s, want %s", body, want)
		}
		switch r.URL.Query().Get("method") {
		case "sales.RawTrade.searchSelfOrder":
			io.WriteString(w, `{"status":0,"data":{"order":[{"tid":9007199254740993}],"total_count":1}}`)
		case "system.ScriptExtension.call":
			io.WriteString(w, `{"status":0,"total":0,"data":[1],"error_info":[]}`)
		default:
			io.WriteString(w, `{"status":0}`)
		}
	})
	want = `["单号","",1.20,0,false]`
	if _, err := c.WMS.StockoutSalesWeighingExt(ctx, wms.StockoutSalesWeighingExtRequest{LogisticsOrTradeNo: "单号", Weight: "1.20"}); err != nil {
		t.Fatal(err)
	}
	want = `[{"is_slave":false}]`
	result, err := c.Sales.RawTradeSearchSelfOrder(ctx, sales.RawTradeSearchSelfOrderRequest{IsSlave: wdt.Ptr(false)}, wdt.Pager{PageSize: 30})
	if err != nil || len(result.Data.Order) != 1 || result.Data.Order[0].Tid != "9007199254740993" {
		t.Fatalf("order decode failed: %v", err)
	}
	want = `["shop",[],[]]`
	req := sales.RawTradePushSelfRequest{ShopNo: "shop", RawTradeList: []sales.RawTradePushSelfRequestRawTradeListItem{}, RawTradeOrderList: []sales.RawTradePushSelfRequestRawTradeOrderListItem{}}
	if _, err := c.Sales.RawTradePushSelf(ctx, req); err != nil {
		t.Fatal(err)
	}
	want = `["shop",[],[],[]]`
	req.DiscountList = []sales.RawTradePushSelfRequestDiscountListItem{}
	if _, err := c.Sales.RawTradePushSelf(ctx, req); err != nil {
		t.Fatal(err)
	}
	want = `["script",[1,2]]`
	raw, err := c.CallEx(ctx, "script", []int{1, 2})
	if err != nil || raw.Total == nil || *raw.Total != 0 || string(raw.Data) != "[1]" || string(raw.ErrorInfo) != "[]" {
		t.Fatalf("script failed: %v", err)
	}
	want = "[]"
	if _, err := c.Call(ctx, "test"); err != nil {
		t.Fatal(err)
	}
}

func TestErrorsAreNotRetried(t *testing.T) {
	for _, tc := range []struct {
		code   int
		body   string
		target any
	}{
		{200, `{"status":100,"message":"参数错误","data":false}`, new(*wdt.APIError)},
		{200, `{"status":101,"message":"超过每分钟最大调用频率限制"}`, new(*wdt.APIError)},
		{200, `{"status":""}`, new(*wdt.DecodeError)},
		{200, `{"status":null}`, new(*wdt.DecodeError)},
		{200, `{}`, new(*wdt.DecodeError)},
		{200, `{`, new(*wdt.DecodeError)},
		{302, "", new(*wdt.HTTPError)},
		{503, "", new(*wdt.HTTPError)},
	} {
		var count atomic.Int32
		c := serverClient(t, func(w http.ResponseWriter, r *http.Request) {
			count.Add(1)
			w.Header().Set("Location", "/redirect")
			w.WriteHeader(tc.code)
			io.WriteString(w, tc.body)
		}, wdt.WithRateLimitRetries(1))
		_, err := c.Call(t.Context(), "test")
		if count.Load() != 1 || !errors.As(err, tc.target) {
			t.Fatalf("got %v after %d calls, want %T", err, count.Load(), tc.target)
		}
	}
}

func TestCancelRateLimitRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	transport := roundTrip(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		calls++
		cancel()
		body := `{"status":100,"message":"超过每分钟最大调用频率限制"}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	c := newClient(t, wdt.WithHTTPClient(&http.Client{Transport: transport}), wdt.WithRateLimitRetries(1))
	if _, err := c.Call(ctx, "test"); !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatalf("retry: %v", err)
	}
}

func TestSellers(t *testing.T) {
	c := serverClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !r.Close {
			t.Error("expected connection close")
		}
		fmt.Fprintf(w, `{"status":0,"data":%q}`, r.URL.Query().Get("sid"))
	}, wdt.WithMultiTenant(true))
	other, err := c.ForSeller("shopB")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 10 {
		for sid, client := range map[string]*wdt.Client{"shop+A": c, "shopB": other} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				res, err := client.Call(t.Context(), "test")
				if err != nil || string(res.Data) != strconv.Quote(sid) {
					t.Errorf("seller %s: %v", sid, err)
				}
			}()
		}
	}
	wg.Wait()
}

func TestValidationAndTransport(t *testing.T) {
	checkField := func(err error, field string) {
		t.Helper()
		var invalid *wdt.ValidationError
		if !errors.As(err, &invalid) || invalid.Field != field {
			t.Fatalf("expected ValidationError for %s, got %v", field, err)
		}
	}
	for _, opt := range []wdt.Option{wdt.WithBaseURL("https://invalid/?a=b"), wdt.WithTimeout(0), wdt.WithHTTPClient(nil), wdt.WithRateLimitRetries(-1)} {
		if _, err := wdt.NewClient("seller", "app", "secret:salt", opt); err == nil {
			t.Error("accepted invalid option")
		}
	}
	_, err := wdt.NewClient("seller", "app", "secret")
	checkField(err, "appSecret")
	calls := 0
	transport := roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		r.Body.Close()
		return nil, context.DeadlineExceeded
	})
	c := newClient(t, wdt.WithHTTPClient(&http.Client{Transport: transport}), wdt.WithRateLimitRetries(2))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.Call(ctx, "test"); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	_, err = c.Call(t.Context(), "test", wdt.Decimal("1,2"))
	checkField(err, "args")
	var encode *json.MarshalerError
	if !errors.As(err, &encode) {
		t.Fatal("missing original JSON encoding error")
	}
	_, err = c.PageCall(t.Context(), "test", wdt.Pager{})
	checkField(err, "page_size")
	_, err = c.PageCall(t.Context(), "test", wdt.Pager{PageSize: 1, PageNo: -1})
	checkField(err, "page_no")
	_, err = c.CallEx(t.Context(), " ")
	checkField(err, "script")
	_, err = c.ForSeller(" ")
	checkField(err, "sid")
	if calls != 0 {
		t.Fatal("invalid request reached transport")
	}
	_, err = c.Call(t.Context(), "test")
	var network *wdt.TransportError
	if calls != 1 || !errors.As(err, &network) || !errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "sign=") {
		t.Errorf("transport: %v", err)
	}
}
