// Command order queries two pages of orders from a local ERP fixture.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	wdt "github.com/whalesky-labs/wangdian-sdk-golang"
	"github.com/whalesky-labs/wangdian-sdk-golang/services/sales"
)

func main() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("method") != "sales.RawTrade.searchSelfOrder" || query.Get("sid") != "seller-b" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch query.Get("page_no") {
		case "0":
			io.WriteString(w, `{"status":0,"data":{"total_count":2,"order":[{"tid":"00001234"}]}}`)
		case "1":
			io.WriteString(w, `{"status":0,"data":{"order":[{"tid":9007199254740993}]}}`)
		default:
			io.WriteString(w, `{"status":0,"data":{"order":[]}}`)
		}
	}))
	defer server.Close()

	client, err := wdt.NewClient("seller-a", "demo", "demo:salt", wdt.WithBaseURL(server.URL), wdt.WithMultiTenant(true))
	if err != nil {
		log.Fatal(err)
	}
	seller, err := client.ForSeller("seller-b")
	if err != nil {
		log.Fatal(err)
	}
	req := sales.RawTradeSearchSelfOrderRequest{
		ShopNo:    "S001",
		StartTime: "2026-12-01 00:00:00",
		EndTime:   "2026-12-01 01:00:00",
	}
	page := wdt.Pager{PageSize: 1, CalcTotal: true}
	for {
		resp, err := seller.Sales.RawTradeSearchSelfOrder(context.Background(), req, page)
		if err != nil {
			log.Fatal(err)
		}
		if resp.Total != nil {
			fmt.Println("订单总数", *resp.Total)
		}
		for _, order := range resp.Data.Order {
			fmt.Println("原始单号", order.Tid)
		}
		if len(resp.Data.Order) < page.PageSize {
			break
		}
		page.CalcTotal = false
		page.PageNo++
	}
}
