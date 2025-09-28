package plausible

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func mockServer(t *testing.T, wantPath string, wantAuth bool, handler func(w http.ResponseWriter, r *http.Request)) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if wantAuth {
			if got := r.Header.Get("Authorization"); got == "" {
				http.Error(w, "missing auth", http.StatusUnauthorized)
				return
			}
		}
		handler(w, r)
	}))
}

func TestClient_Query_OK(t *testing.T) {
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}

	srv := mockServer(t, "/api/v2/query", true, func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := r.Body.Close(); err != nil {
				t.Logf("error closing request body: %v", err)
			}
		}()
		var q Query
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if q.SiteID != siteID {
			t.Fatalf("site id: %v", q.SiteID)
		}
		w.Header().Set("Content-Type", "application/json")
		io := `{
			"results":[{"metrics":[123,456], "dimensions": []}],
			"meta":{},
			"query":{"site_id":"` + siteID + `"}
		}`
		w.WriteHeader(200)
		if _, err := w.Write([]byte(io)); err != nil {
			t.Logf("error writing response: %v", err)
		}
	})
	defer srv.Close()

	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "key"
	}
	c := NewClient(apiKey, srv.Client())
	c.BaseURL = srv.URL
	q := NewAggregate(siteID, []string{"visitors", "pageviews"}, Preset("7d"))
	resp, err := c.Query(context.Background(), q)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(resp.Results) != 1 {
		t.Fatalf("results len: %d", len(resp.Results))
	}
	v, _ := resp.Results[0].MetricInt(0)
	if v != 123 {
		t.Fatalf("visitors: %d", v)
	}
}

func TestClient_Query_HttpError(t *testing.T) {
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}

	srv := mockServer(t, "/api/v2/query", true, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad", 418)
	})
	defer srv.Close()

	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "key"
	}
	c := NewClient(apiKey, srv.Client())
	c.BaseURL = srv.URL
	_, err := c.Query(context.Background(), NewAggregate(siteID, []string{"visitors"}, Preset("7d")))
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestTimeseries_WithTimeLabels(t *testing.T) {
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}

	srv := mockServer(t, "/api/v2/query", true, func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := r.Body.Close(); err != nil {
				t.Logf("error closing request body: %v", err)
			}
		}()
		var q Query
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(q.Dimensions) != 1 || q.Dimensions[0] != "time:day" {
			t.Fatalf("dimensions: %#v", q.Dimensions)
		}
		w.Header().Set("Content-Type", "application/json")
		io := `{
			"results":[{"metrics":[10], "dimensions":["2025-09-27"]}],
			"meta":{"time_labels":["2025-09-27","2025-09-28"]},
			"query":{"site_id":"` + siteID + `"}
		}`
		w.WriteHeader(200)
		if _, err := w.Write([]byte(io)); err != nil {
			t.Logf("error writing response: %v", err)
		}
	})
	defer srv.Close()

	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "key"
	}
	c := NewClient(apiKey, srv.Client())
	c.BaseURL = srv.URL
	q := NewTimeseries(siteID, []string{"visitors"}, Preset("7d"), "time:day", WithTimeLabels())
	_, err := c.Query(context.Background(), q)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

func TestBreakdown_WithFiltersAndOrder(t *testing.T) {
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}

	srv := mockServer(t, "/api/v2/query", true, func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := r.Body.Close(); err != nil {
				t.Logf("error closing request body: %v", err)
			}
		}()
		var q map[string]any
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if _, ok := q["order_by"]; !ok {
			t.Fatalf("missing order_by")
		}
		if _, ok := q["filters"]; !ok {
			t.Fatalf("missing filters")
		}
		w.Header().Set("Content-Type", "application/json")
		io := `{
			"results":[{"metrics":[3.14], "dimensions":["/pricing"]}],
			"meta":{},
			"query":{"site_id":"` + siteID + `"}
		}`
		w.WriteHeader(200)
		if _, err := w.Write([]byte(io)); err != nil {
			t.Logf("error writing response: %v", err)
		}
	})
	defer srv.Close()

	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "key"
	}
	c := NewClient(apiKey, srv.Client())
	c.BaseURL = srv.URL
	q := NewBreakdown(siteID,
		[]string{"views_per_visit"},
		Preset("30d"),
		[]string{"event:page"},
		WithOrder("views_per_visit", "desc"),
		WithFilters(Contains("event:page", "/pricing")),
		WithPagination(50, 0),
	)
	_, err := c.Query(context.Background(), q)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
}

func TestRealtimeVisitors(t *testing.T) {
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}

	srv := mockServer(t, "/api/v2/query", true, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io := `{"results":[{"metrics":[7],"dimensions":[]}],"meta":{},"query":{"site_id":"` + siteID + `"}}`
		w.WriteHeader(200)
		if _, err := w.Write([]byte(io)); err != nil {
			t.Logf("error writing response: %v", err)
		}
	})
	defer srv.Close()

	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "key"
	}
	c := NewClient(apiKey, srv.Client())
	c.BaseURL = srv.URL
	got, err := c.RealtimeVisitors(context.Background(), siteID)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got != 7 {
		t.Fatalf("want 7, got %d", got)
	}
}

func TestDateRange_Marshal(t *testing.T) {
	// Preset
	drPreset := Preset("7d")
	b, err := json.Marshal(&drPreset)
	if err != nil || string(b) != `"7d"` {
		t.Fatalf("preset: %s %v", string(b), err)
	}
	// Range
	now := time.Date(2025, 9, 28, 12, 0, 0, 0, time.UTC)
	start := now.Add(-time.Hour)
	drRange := Range(start, now)
	b, err = json.Marshal(&drRange)
	if err != nil {
		t.Fatalf("range: %v", err)
	}
	var arr []string
	if err := json.Unmarshal(b, &arr); err != nil || len(arr) != 2 {
		t.Fatalf("range json: %s", string(b))
	}
}
