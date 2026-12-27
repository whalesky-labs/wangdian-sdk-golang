package wangdian_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	wdt "github.com/whalesky-labs/wangdian-sdk-golang"
	"github.com/whalesky-labs/wangdian-sdk-golang/types"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// Check every public entry through the same HTTP boundary as a real call.
func TestCatalog(t *testing.T) {
	checkCatalog(t, nil)
}

func checkCatalog(t *testing.T, samples map[string]types.Raw) {
	var catalog []struct {
		Method              string
		Args                []types.Raw
		Paged, OptionalLast bool
	}
	if err := json.Unmarshal(readFile(t, "cmd/sdkgen/catalog.json"), &catalog); err != nil {
		t.Fatal(err)
	}
	index := map[string][]string{}
	row := regexp.MustCompile(`(?m)^\| \[([^]]+)\]\([^)]+\) \| \[(\w+)\.(\w+)\]\(\.\./(services/\w+/\w+_gen\.go)#L\d+\)`)
	files := map[string]string{}
	for _, match := range row.FindAllStringSubmatch(string(readFile(t, "docs/api.md")), -1) {
		method, path := match[1], match[4]
		if previous, ok := files[path]; ok {
			t.Fatalf("%s and %s share %s", previous, method, path)
		}
		files[path] = method
		src := string(readFile(t, path))
		if strings.HasSuffix(path, "/service_gen.go") || !strings.Contains(src, "func (s *Service) "+match[3]+"(") {
			t.Fatalf("%s links to the wrong file: %s", method, path)
		}
		index[method] = match[2:4]
	}
	if len(index) != len(catalog) || len(catalog) != 190 {
		t.Fatalf("index=%d catalog=%d", len(index), len(catalog))
	}
	for _, op := range catalog {
		t.Run(op.Method, func(t *testing.T) {
			names, ok := index[op.Method]
			if !ok {
				t.Fatal("missing method in index")
			}
			calls := 0
			transport := roundTrip(func(r *http.Request) (*http.Response, error) {
				calls++
				defer r.Body.Close()
				q := r.URL.Query()
				if q.Get("method") != op.Method || q.Has("page_no") != op.Paged || q.Has("page_size") != op.Paged || q.Has("calc_total") != op.Paged {
					t.Errorf("wrong method or pagination")
				}
				var args []types.Raw
				if err := json.NewDecoder(r.Body).Decode(&args); err != nil {
					t.Fatal(err)
				}
				want := len(op.Args)
				if op.OptionalLast {
					want--
				}
				if len(args) != want {
					t.Errorf("got %d arguments, want %d", len(args), want)
				}
				body := `{"status":0}`
				if sample, ok := samples[op.Method]; ok {
					body = string(sample)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			c := newClient(t, wdt.WithHTTPClient(&http.Client{Transport: transport}))
			service := reflect.ValueOf(c).Elem().FieldByName(names[0])
			if !service.IsValid() {
				t.Fatal("missing service")
			}
			fn := service.MethodByName(names[1])
			if !fn.IsValid() {
				t.Fatal("missing method")
			}
			request := reflect.New(fn.Type().In(1)).Elem()
			setDecimals(request)
			inputs := []reflect.Value{reflect.ValueOf(context.Background()), request}
			if op.Paged {
				inputs = append(inputs, reflect.ValueOf(wdt.Pager{PageSize: 10}))
			}
			out := fn.Call(inputs)
			if err := out[1].Interface(); err != nil {
				t.Fatal(err)
			}
			if calls != 1 || out[0].IsNil() {
				t.Fatal("expected one request and a response")
			}
		})
	}
}

func setDecimals(v reflect.Value) {
	if v.Type() == reflect.TypeFor[wdt.Decimal]() {
		v.SetString("1.20")
		return
	}
	if v.Kind() == reflect.Struct {
		for i := 0; i < v.NumField(); i++ {
			setDecimals(v.Field(i))
		}
	}
}
