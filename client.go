package plausible

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client wraps HTTP access to Plausible Stats API v2.
//
// Usage:
//
//	// Create a client (nil httpClient uses http.DefaultClient).
//	c := plausible.NewClient("plausible_api_key", nil)
//
//	// Simple aggregate for last 7d.
//	q := NewAggregate("example.com", []string{"visitors"}, Preset("7d"))
//	resp, err := c.Query(context.Background(), q)
//	if err != nil {
//		panic(err)
//	}
//	v, _ := resp.Results[0].MetricInt(0)
//	fmt.Println("visitors:", v)
type Client struct {
	// BaseURL defaults to "https://plausible.io/api/v2/query"
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// NewClient constructs a Client. If httpClient is nil, http.DefaultClient is used.
func NewClient(apiKey string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{
		BaseURL:    "https://plausible.io/api/v2/query",
		APIKey:     apiKey,
		HTTPClient: httpClient,
	}
}

// Query performs a POST to /api/v2/query with the provided Query.
func (c *Client) Query(ctx context.Context, q Query) (*Response, error) {
	if c.APIKey == "" {
		return nil, errors.New("API key is required")
	}
	body, err := json.Marshal(q)
	if err != nil {
		return nil, fmt.Errorf("marshal query: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer func() {
		if closeErr := res.Body.Close(); closeErr != nil {
			// Log or handle the close error but don't override the main error
			if err == nil {
				err = fmt.Errorf("close response body: %w", closeErr)
			}
		}
	}()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("http %d: %s", res.StatusCode, string(data))
	}

	var out Response
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &out, nil
}

// RealtimeVisitors Convenience: RealtimeVisitors returns unique visitors for the last 5 minutes.
func (c *Client) RealtimeVisitors(ctx context.Context, siteID string) (int64, error) {
	end := time.Now().UTC()
	start := end.Add(-5 * time.Minute)
	q := NewAggregate(siteID, []string{"visitors"}, Range(start, end))
	resp, err := c.Query(ctx, q)
	if err != nil {
		return 0, err
	}
	if len(resp.Results) == 0 || len(resp.Results[0].Metrics) == 0 {
		return 0, nil
	}
	return resp.Results[0].MetricInt(0)
}
