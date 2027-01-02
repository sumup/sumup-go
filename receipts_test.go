package sumup_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sumup/sumup-go"
	"github.com/sumup/sumup-go/client"
)

func TestReceiptsGet_AddressLines(t *testing.T) {
	t.Parallel()

	t.Run("decodes and marshals address_line1 and address_line2", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1.1/receipts/tx-123" || r.URL.Query().Get("mid") != "M123" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"merchant_data": {
					"merchant_profile": {
						"address": {
							"address_line1": "Sample street 1",
							"address_line2": "Floor 2",
							"city": "Berlin"
						}
					}
				}
			}`))
		}))
		defer server.Close()

		sdk := sumup.NewClient(client.WithBaseURL(server.URL), client.WithAPIKey("test"))
		receipt, err := sdk.Receipts.Get(t.Context(), "tx-123", sumup.ReceiptsGetParams{Mid: "M123"})
		if err != nil {
			t.Fatalf("Receipts.Get returned error: %v", err)
		}
		if receipt.MerchantData == nil || receipt.MerchantData.MerchantProfile == nil || receipt.MerchantData.MerchantProfile.Address == nil {
			t.Fatalf("expected merchant address to be populated: %+v", receipt)
		}

		addr := receipt.MerchantData.MerchantProfile.Address
		if addr.AddressLine1 == nil || *addr.AddressLine1 != "Sample street 1" {
			t.Errorf("AddressLine1 = %v, want %q", addr.AddressLine1, "Sample street 1")
		}
		if addr.AddressLine2 == nil || *addr.AddressLine2 != "Floor 2" {
			t.Errorf("AddressLine2 = %v, want %q", addr.AddressLine2, "Floor 2")
		}
		if addr.City == nil || *addr.City != "Berlin" {
			t.Errorf("City = %v, want %q", addr.City, "Berlin")
		}

		encoded, err := json.Marshal(addr)
		if err != nil {
			t.Fatalf("json.Marshal(addr) returned error: %v", err)
		}
		raw := string(encoded)
		if !strings.Contains(raw, `"address_line1":"Sample street 1"`) {
			t.Errorf("encoded address missing address_line1: %s", raw)
		}
		if !strings.Contains(raw, `"address_line2":"Floor 2"`) {
			t.Errorf("encoded address missing address_line2: %s", raw)
		}
	})

	t.Run("omits absent address lines", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"merchant_data": {
					"merchant_profile": {
						"address": {
							"city": "Berlin"
						}
					}
				}
			}`))
		}))
		defer server.Close()

		sdk := sumup.NewClient(client.WithBaseURL(server.URL), client.WithAPIKey("test"))
		receipt, err := sdk.Receipts.Get(t.Context(), "tx-123", sumup.ReceiptsGetParams{Mid: "M123"})
		if err != nil {
			t.Fatalf("Receipts.Get returned error: %v", err)
		}

		addr := receipt.MerchantData.MerchantProfile.Address
		if addr == nil {
			t.Fatal("expected merchant address to be populated")
		}
		if addr.AddressLine1 != nil {
			t.Errorf("AddressLine1 = %q, want nil", *addr.AddressLine1)
		}
		if addr.AddressLine2 != nil {
			t.Errorf("AddressLine2 = %q, want nil", *addr.AddressLine2)
		}
		if addr.City == nil || *addr.City != "Berlin" {
			t.Errorf("City = %v, want %q", addr.City, "Berlin")
		}

		encoded, err := json.Marshal(addr)
		if err != nil {
			t.Fatalf("json.Marshal(addr) returned error: %v", err)
		}
		raw := string(encoded)
		if strings.Contains(raw, "address_line1") || strings.Contains(raw, "address_line2") {
			t.Errorf("encoded address should omit unset address lines: %s", raw)
		}
		if !strings.Contains(raw, `"city":"Berlin"`) {
			t.Errorf("encoded address missing city: %s", raw)
		}
	})
}
