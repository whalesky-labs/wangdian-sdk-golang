package signature

import (
	"net/url"
	"testing"
)

func TestSign(t *testing.T) {
	q := url.Values{
		"v": {"1.0"}, "sid": {"test"}, "method": {"test.method"}, "timestamp": {"123"},
		"key": {"app"}, "salt": {"salt"}, "page_size": {"30"}, "page_no": {"0"}, "calc_total": {"1"},
	}
	const want = "062b1d3cd981fe810309d25cfee69221"
	for i := 0; i < 2; i++ {
		got := Sign(q, []byte(`["测试&",1.20,false]`), "secret")
		if got != want {
			t.Fatalf("sign = %s, want %s", got, want)
		}
		q.Set("sign", got)
	}
}
