package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TradersPost/traderspost-go-sdk"
)

const account = `{"id": "00000000-0000-4000-b000-000000000001", "name": "Test account", "status": "paid", "timezone": "America/New_York", "is_active": true}`

// newClient calls an API that answers as TradersPost does. Add the calls that your app makes.
func newClient(t *testing.T) *traderspost.Client {
	api := http.NewServeMux()
	api.HandleFunc("GET /v1/account", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, account)
	})
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	client, err := traderspost.NewClient(traderspost.WithToken("test-token"), traderspost.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}

	return client
}

func TestItConnects(t *testing.T) {
	var out strings.Builder
	if err := run(t.Context(), newClient(t), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Connected to TradersPost as Test account.\n" {
		t.Errorf("it said %q", out.String())
	}
}
