package sumup_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sumup/sumup-go"
	"github.com/sumup/sumup-go/client"
)

func TestDeprecationHandler(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Link", `</next>; rel="next"`)
		w.Header().Add("Link", `</v2>; rel="successor-version", </guide>; rel="deprecation"`)
		if r.URL.Path != "/v0.1/checkouts/invalid" {
			w.Header().Set("Deprecation", "@1798761600")
		} else {
			w.Header().Set("Deprecation", "invalid")
		}
		if r.URL.Path == "/v0.1/checkouts/updated" {
			w.Header().Set("Sunset", "Thu, 01 Jul 2027 00:00:00 GMT")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	}))
	defer server.Close()
	var notices []client.Deprecation
	sdk := sumup.NewClient(client.WithBaseURL(server.URL), client.WithAPIKey("test"), client.WithDeprecationHandler(func(_ context.Context, d client.Deprecation) {
		notices = append(notices, d)
		panic("unavailable logger")
	}))
	for _, id := range []string{"invalid", "first", "second", "updated"} {
		if _, err := sdk.Checkouts.Get(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
	want := client.Deprecation{
		OperationID:      "GetCheckout",
		DeprecatedAt:     time.Unix(1798761600, 0).UTC(),
		SuccessorVersion: "/v2",
		Documentation:    "/guide",
	}
	if len(notices) != 2 || notices[0] != want || notices[1].SunsetAt.Format(time.DateOnly) != "2027-07-01" {
		t.Fatalf("unexpected deprecations: %+v", notices)
	}
}
