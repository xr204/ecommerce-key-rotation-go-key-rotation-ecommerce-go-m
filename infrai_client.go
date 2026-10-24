package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

type Envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    map[string]any  `json:"error"`
	Metadata map[string]any  `json:"metadata"`
}
type Client struct {
	BaseURL, Key string
	HTTP         *http.Client
}

func NewClient() (*Client, error) {
	k := os.Getenv("INFRAI_API_KEY")
	if k == "" {
		return nil, fmt.Errorf("INFRAI_API_KEY is required")
	}
	return &Client{BaseURL: "https://api.infrai.cc", Key: k, HTTP: &http.Client{Timeout: 20 * time.Second}}, nil
}

func (c *Client) Do(method, path string, body any, out any) error {
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	for attempt := 0; attempt < 4; attempt++ {
		var payload io.Reader
		if bodyBytes != nil {
			payload = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequest(method, c.BaseURL+path, payload)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.Key)
		req.Header.Set("Content-Type", "application/json")
		res, err := c.HTTP.Do(req)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return readErr
		}
		var env Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			return fmt.Errorf("invalid Infrai envelope: %w", err)
		}
		if res.StatusCode == 429 {
			wait := time.Duration(1<<attempt) * time.Second
			if v := res.Header.Get("Retry-After"); v != "" {
				if n, e := strconv.Atoi(v); e == nil {
					wait = time.Duration(n) * time.Second
				}
			}
			time.Sleep(wait)
			continue
		}
		if !env.OK {
			return fmt.Errorf("Infrai request rejected: %v", env.Error)
		}
		if res.StatusCode >= 500 {
			return fmt.Errorf("Infrai server response %s", res.Status)
		}
		if out != nil && len(env.Data) > 0 {
			return json.Unmarshal(env.Data, out)
		}
		return nil
	}
	return fmt.Errorf("rate limit persisted after retries")
}
