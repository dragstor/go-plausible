package plausible_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	"github.com/dragstor/go-plausible"
)

func ExampleNewClient() {
	// In production, load API key from environment variable
	// Create .env file with PLAUSIBLE_API_KEY=your-key-here
	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "YOUR-API-KEY"
	}
	client := plausible.NewClient(apiKey, nil)
	_ = client // ready to use
	// Output:
}

func ExampleClient_Query() {
	// In production, load API key from environment variable
	// Create .env file with PLAUSIBLE_API_KEY=your-key-here
	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "YOUR-API-KEY"
	}
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}
	// Use a mock server to avoid real network calls
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io := `{"results":[{"metrics":[1],"dimensions":[]} , {"metrics":[2],"dimensions":[]}],"meta":{},"query":{"site_id":"` + siteID + `"}}`
		w.WriteHeader(200)
		if _, err := w.Write([]byte(io)); err != nil {
			fmt.Printf("error writing response: %v\n", err)
		}
	}))
	defer srv.Close()

	client := plausible.NewClient(apiKey, srv.Client())
	client.BaseURL = srv.URL

	q := plausible.NewAggregate(siteID,
		[]string{"visitors", "pageviews"},
		plausible.Preset("30d"),
	)

	// NOTE: This will perform a network call if executed.
	// It's meant for documentation only.
	result, err := client.Query(context.Background(), q)
	if err != nil {
		fmt.Printf("Error querying stats: %v\n", err)
		return
	}
	fmt.Printf("Got results for %d metrics\n", len(result.Results))
	// Output: Got results for 2 metrics
}

func ExampleNewTimeseries() {
	// In production, load API key from environment variable
	// Create .env file with PLAUSIBLE_API_KEY=your-key-here
	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "YOUR-API-KEY"
	}
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// 7 rows for 7 data points
		io := `{"results":[{"metrics":[1],"dimensions":["2025-09-22"]},{"metrics":[1],"dimensions":["2025-09-23"]},{"metrics":[1],"dimensions":["2025-09-24"]},{"metrics":[1],"dimensions":["2025-09-25"]},{"metrics":[1],"dimensions":["2025-09-26"]},{"metrics":[1],"dimensions":["2025-09-27"]},{"metrics":[1],"dimensions":["2025-09-28"]}],"meta":{"time_labels":["2025-09-22","2025-09-23","2025-09-24","2025-09-25","2025-09-26","2025-09-27","2025-09-28"]},"query":{"site_id":"` + siteID + `"}}`
		w.WriteHeader(200)
		if _, err := w.Write([]byte(io)); err != nil {
			fmt.Printf("error writing response: %v\n", err)
		}
	}))
	defer srv.Close()

	client := plausible.NewClient(apiKey, srv.Client())
	client.BaseURL = srv.URL

	q := plausible.NewTimeseries(siteID,
		[]string{"visitors"}, plausible.Preset("7d"), "time:day",
		plausible.WithTimeLabels())

	result, err := client.Query(context.Background(), q)
	if err != nil {
		fmt.Printf("Error querying timeseries: %v\n", err)
		return
	}
	fmt.Printf("Timeseries has %d data points\n", len(result.Results))
	// Output: Timeseries has 7 data points
}

func ExampleNewBreakdown() {
	// In production, load API key from environment variable
	// Create .env file with PLAUSIBLE_API_KEY=your-key-here
	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "YOUR-API-KEY"
	}
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// 100 rows for the top 100 pages
		w.WriteHeader(200)
		if _, err := w.Write([]byte(`{"results": [`)); err != nil {
			fmt.Printf("error writing response: %v\n", err)
			return
		}
		for i := 0; i < 100; i++ {
			row := fmt.Sprintf(`{"metrics":[%d],"dimensions":["/page-%d"]}`, i+1, i+1)
			if i < 99 {
				row += ","
			}
			if _, err := w.Write([]byte(row)); err != nil {
				fmt.Printf("error writing response: %v\n", err)
				return
			}
		}
		if _, err := w.Write([]byte(`], "meta":{}, "query":{"site_id":"` + siteID + `"}}`)); err != nil {
			fmt.Printf("error writing response: %v\n", err)
		}
	}))
	defer srv.Close()

	client := plausible.NewClient(apiKey, srv.Client())
	client.BaseURL = srv.URL

	// Top pages by pageviews, last 30d
	q := plausible.NewBreakdown(siteID,
		[]string{"pageviews"},
		plausible.Preset("30d"),
		[]string{"event:page"},
		plausible.WithOrder("pageviews", "desc"),
		plausible.WithPagination(100, 0))

	result, err := client.Query(context.Background(), q)
	if err != nil {
		fmt.Printf("Error querying breakdown: %v\n", err)
		return
	}
	fmt.Printf("Found %d pages\n", len(result.Results))
	// Output: Found 100 pages
}

func ExampleClient_RealtimeVisitors() {
	// In production, load API key from environment variable
	// Create .env file with PLAUSIBLE_API_KEY=your-key-here
	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "YOUR-API-KEY"
	}
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io := `{"results":[{"metrics":[0],"dimensions":[]}],"meta":{},"query":{"site_id":"` + siteID + `"}}`
		w.WriteHeader(200)
		if _, err := w.Write([]byte(io)); err != nil {
			fmt.Printf("error writing response: %v\n", err)
		}
	}))
	defer srv.Close()

	client := plausible.NewClient(apiKey, srv.Client())
	client.BaseURL = srv.URL
	n, err := client.RealtimeVisitors(context.Background(), siteID)
	if err != nil {
		fmt.Printf("Error getting realtime visitors: %v\n", err)
		return
	}
	fmt.Printf("Current visitors: %d\n", n)
	// Output: Current visitors: 0
}

func ExampleFilter() {
	// Create a filter that matches visitors from Serbia who visited the pricing page
	filter := plausible.And(
		plausible.Is("visit:country_name", "Serbia"),
		plausible.Contains("event:page", "/pricing"),
	)
	fmt.Printf("Filter expression: %s\n", filter)
	// Output: Filter expression: visit:country_name==Serbia;event:page=@/pricing
}

func ExampleRange() {
	start := time.Now().Add(-30 * 24 * time.Hour)
	end := time.Now()
	dateRange := plausible.Range(start, end)
	// DateRange has unexported fields, so we can't directly access them
	_ = dateRange
	fmt.Println("Created a 30-day date range")
	// Output: Created a 30-day date range
}

func ExampleWithImports() {
	// In production, load API key from environment variable
	// Create .env file with PLAUSIBLE_API_KEY=your-key-here
	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "YOUR-API-KEY"
	}
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io := `{"results":[{"metrics":[1],"dimensions":[]}],"meta":{"imports_included":true},"query":{"site_id":"` + siteID + `"}}`
		w.WriteHeader(200)
		if _, err := w.Write([]byte(io)); err != nil {
			fmt.Printf("error writing response: %v\n", err)
		}
	}))
	defer srv.Close()

	client := plausible.NewClient(apiKey, srv.Client())
	client.BaseURL = srv.URL

	// Query with imports included
	q := plausible.NewAggregate(siteID,
		[]string{"visitors", "pageviews"},
		plausible.Preset("30d"),
		plausible.WithImports(),
	)

	result, err := client.Query(context.Background(), q)
	if err != nil {
		fmt.Printf("Error querying stats with imports: %v\n", err)
		return
	}
	n := len(result.Results)
	s := "s"
	if n == 1 {
		s = ""
	}
	fmt.Printf("Query completed with imports included: %d result%s\n", n, s)
	// Output: Query completed with imports included: 1 result
}

func ExampleWithTotalRows() {
	// In production, load API key from environment variable
	// Create .env file with PLAUSIBLE_API_KEY=your-key-here
	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "YOUR-API-KEY"
	}
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// 10 rows, also include meta.total_rows to demonstrate the option
		w.WriteHeader(200)
		if _, err := w.Write([]byte(`{"results": [`)); err != nil {
			fmt.Printf("error writing response: %v\n", err)
			return
		}
		for i := 0; i < 10; i++ {
			row := fmt.Sprintf(`{"metrics":[%d],"dimensions":["/page-%d"]}`, i+1, i+1)
			if i < 9 {
				row += ","
			}
			if _, err := w.Write([]byte(row)); err != nil {
				fmt.Printf("error writing response: %v\n", err)
				return
			}
		}
		if _, err := w.Write([]byte(`], "meta":{"total_rows":10}, "query":{"site_id":"` + siteID + `"}}`)); err != nil {
			fmt.Printf("error writing response: %v\n", err)
		}
	}))
	defer srv.Close()

	client := plausible.NewClient(apiKey, srv.Client())
	client.BaseURL = srv.URL

	// Query with total rows included
	q := plausible.NewBreakdown(siteID,
		[]string{"pageviews"},
		plausible.Preset("30d"),
		[]string{"event:page"},
		plausible.WithTotalRows(),
		plausible.WithPagination(10, 0),
	)

	result, err := client.Query(context.Background(), q)
	if err != nil {
		fmt.Printf("Error querying stats with total rows: %v\n", err)
		return
	}
	fmt.Printf("Query completed with total rows info: %d results\n", len(result.Results))
	// Output: Query completed with total rows info: 10 results
}

func ExampleWithDimensions() {
	// In production, load API key from environment variable
	// Create .env file with PLAUSIBLE_API_KEY=your-key-here
	apiKey := os.Getenv("PLAUSIBLE_API_KEY")
	if apiKey == "" {
		apiKey = "YOUR-API-KEY"
	}
	siteID := os.Getenv("PLAUSIBLE_TEST_SITE")
	if siteID == "" {
		siteID = "example.com"
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io := `{"results":[{"metrics":[42],"dimensions":["/pricing","US"]}],"meta":{},"query":{"site_id":"` + siteID + `"}}`
		w.WriteHeader(200)
		if _, err := w.Write([]byte(io)); err != nil {
			fmt.Printf("error writing response: %v\n", err)
		}
	}))
	defer srv.Close()

	client := plausible.NewClient(apiKey, srv.Client())
	client.BaseURL = srv.URL

	// Query with custom dimensions
	q := plausible.NewAggregate(siteID,
		[]string{"pageviews"},
		plausible.Preset("30d"),
		plausible.WithDimensions("event:page", "visit:country"),
	)

	result, err := client.Query(context.Background(), q)
	if err != nil {
		fmt.Printf("Error querying stats with custom dimensions: %v\n", err)
		return
	}
	n := len(result.Results)
	s := "s"
	if n == 1 {
		s = ""
	}
	fmt.Printf("Query completed with custom dimensions: %d result%s\n", n, s)
	// Output: Query completed with custom dimensions: 1 result
}
