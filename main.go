package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

func main() {
	c, err := NewClient()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := rotateTemporaryKey(c, "checkout"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var logs any
	if err := c.Do("GET", "/v1/logs/search?"+url.Values{"q": {"checkout old api key"}}.Encode(), nil, &logs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	o := Order{ID: "ord-1001", TotalCents: 1299, Customer: "customer-42"}
	plan, err := planOrder(o)
	if err != nil {
		panic(err)
	}
	b, _ := json.MarshalIndent(map[string]any{"order": o, "plan": plan}, "", "  ")
	fmt.Println(string(b))
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	_ = http.ListenAndServe(":8080", nil)
}
