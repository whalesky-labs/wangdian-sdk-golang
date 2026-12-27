// Command quickstart demonstrates a paginated shop query against a local mock.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	wdt "github.com/whalesky-labs/wangdian-sdk-golang"
	"github.com/whalesky-labs/wangdian-sdk-golang/services/setting"
)

func main() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openapi" || r.URL.Query().Get("method") != "setting.Shop.queryShop" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"status":0,"data":{"total_count":1,"details":[{"shop_no":"S001","shop_name":"演示店铺"}]}}`)
	}))
	defer server.Close()
	client, err := wdt.NewClient("demo", "demo", "demo:salt", wdt.WithBaseURL(server.URL))
	if err != nil {
		log.Fatal(err)
	}
	page := wdt.Pager{PageSize: 30, CalcTotal: true}
	resp, err := client.Setting.ShopQueryShop(context.Background(), setting.ShopQueryShopRequest{}, page)
	if err != nil {
		log.Fatal(err)
	}
	for _, shop := range resp.Data.Details {
		fmt.Println(shop.ShopNo, shop.ShopName)
	}
}
