package cli

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/voska/vtexkit/store"
)

func TestDeliveryWindowClock(t *testing.T) {
	const logistics = `{"logisticsInfo":[{"slas":[{"name":"Scheduled","availableDeliveryWindows":[
		{"startDateUtc":"2026-12-18T09:00:00+00:00","endDateUtc":"2026-12-18T12:00:59+00:00"},
		{"startDateUtc":"2026-12-19T00:15:00Z","endDateUtc":"2026-12-19T01:15:00Z"}
	]}]}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/simulation"):
			_, _ = w.Write([]byte(logistics))
		case strings.HasSuffix(r.URL.Path, "/authenticated/user"):
			_, _ = w.Write([]byte(`{"user":"a@b.c"}`))
		case strings.Contains(r.URL.Path, "/api/sessions"):
			_, _ = w.Write([]byte(`{"namespaces":{"checkout":{"orderFormId":{"value":"OF"}}}}`))
		default:
			_, _ = w.Write([]byte(`{"shippingData":` + logistics + `}`))
		}
	}))
	defer srv.Close()

	for name, run := range map[string]func(*Globals) error{
		"windows":  (&DeliveryWindowsCmd{}).Run,
		"simulate": (&DeliverySimulateCmd{CEP: "01310100", SKU: "134", Seller: "1", Qty: 1}).Run,
	} {
		g := testGlobals(t, store.Store{Name: "shop", BaseURL: srv.URL, Quirks: store.DeliveryWindowsBRT}, nil)
		for _, jsonMode := range []bool{false, true} {
			g.CLI.JSON = jsonMode
			var err error
			out := captureStdout(t, func() { err = run(g) })
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"Fri 18 Dec  09:00–12:00", "Sat 19 Dec  00:15–01:15"}
			if jsonMode {
				want = []string{`"start":"2026-12-18T09:00:00-03:00"`, `"end":"2026-12-18T12:00:59-03:00"`}
			}
			for _, s := range want {
				if !strings.Contains(out, s) {
					t.Errorf("%s: missing %q in %s", name, s, out)
				}
			}
		}
	}
}
