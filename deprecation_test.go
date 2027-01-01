package sumup_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sumup/sumup-go"
	"github.com/sumup/sumup-go/client"
)

func TestWithLogger(t *testing.T) {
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
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	previous := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(previous) })

	options := []client.ClientOption{client.WithBaseURL(server.URL), client.WithAPIKey("test")}
	if _, err := sumup.NewClient(options...).Checkouts.Get(t.Context(), "first"); err != nil {
		t.Fatal(err)
	}
	if output.Len() != 0 {
		t.Fatalf("unexpected default log: %s", output.String())
	}
	errorsOnly := slog.New(slog.NewJSONHandler(&output, &slog.HandlerOptions{Level: slog.LevelError}))
	if _, err := sumup.NewClient(append(options, client.WithLogger(errorsOnly))...).Checkouts.Get(t.Context(), "filtered"); err != nil {
		t.Fatal(err)
	}
	if output.Len() != 0 {
		t.Fatalf("unexpected filtered log: %s", output.String())
	}

	sdk := sumup.NewClient(append(options, client.WithLogger(logger))...)
	for _, id := range []string{"invalid", "first", "second", "updated"} {
		if _, err := sdk.Checkouts.Get(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
	logs := output.String()
	if strings.Count(logs, "\n") != 3 || strings.Contains(logs, "first") {
		t.Fatalf("unexpected logs: %s", logs)
	}
	for _, field := range []string{
		`"msg":"sumup.api.deprecation"`,
		`"level":"WARN"`,
		`"operation":"GetCheckout"`,
		`"deprecated_at":"2027-01-01T00:00:00Z"`,
		`"successor_version":"/v2"`,
		`"documentation":"/guide"`,
		`"sunset_at":"2027-07-01T00:00:00Z"`,
	} {
		if !strings.Contains(logs, field) {
			t.Errorf("missing %s in %s", field, logs)
		}
	}
}
