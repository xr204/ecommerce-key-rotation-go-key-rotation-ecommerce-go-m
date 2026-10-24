package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestRotateTemporaryKeyRevokesBothKeys(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		data := `{}`
		switch r.URL.Path {
		case "/v1/account/keys/create":
			data = `{"key_id":"old"}`
		case "/v1/account/keys/rotate/old":
			data = `{"key_id":"new"}`
		}
		fmt.Fprintf(w, `{"ok":true,"data":%s}`, data)
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	if err := rotateTemporaryKey(c, "checkout"); err != nil {
		t.Fatal(err)
	}
	want := []string{"POST /v1/account/keys/create", "POST /v1/account/keys/rotate/old", "DELETE /v1/account/keys/revoke/new", "DELETE /v1/account/keys/revoke/old"}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("requests = %v, want %v", paths, want)
	}
}

func TestPlanOrder(t *testing.T) {
	tests := []struct {
		name  string
		in    Order
		valid bool
	}{
		{"complete", Order{ID: "o1", TotalCents: 500, Customer: "c1"}, true},
		{"missing total", Order{ID: "o1", TotalCents: 0, Customer: "c1"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, e := planOrder(tt.in)
			if (e == nil) != tt.valid {
				t.Fatalf("valid=%v err=%v", tt.valid, e)
			}
			if tt.valid && (!p.Checkout || !p.Fulfillment || !p.Receipt || !p.CustomerUpdate) {
				t.Fatal("incomplete plan")
			}
		})
	}
}
