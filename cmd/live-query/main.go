package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dragstor/go-plausible"
)

// loadDotEnv looks for a .env file starting from the current working directory
// and walking up parent directories and loads KEY=VALUE pairs into the
// environment. Existing environment variables are not overwritten.
// You can use any dotenv library instead if you prefer to add this functionality.
func loadDotEnv() {
	cwd, err := os.Getwd()
	if err != nil {
		return
	}
	// Walk up to the filesystem root
	dir := cwd
	var envPath string
	for {
		candidate := filepath.Join(dir, ".env")
		if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
			envPath = candidate
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir { // reached root
			break
		}
		dir = parent
	}
	if envPath == "" {
		return
	}
	f, err := os.Open(envPath)
	if err != nil {
		return
	}
	defer func(f *os.File) {
		err := f.Close()
		if err != nil {
			log.Printf("warning: closing .env file: %v", err)
		}
	}(f)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		// Split on first '='
		eq := strings.IndexRune(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		// Trim surrounding quotes if present
		if (strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\"")) ||
			(strings.HasPrefix(val, "'") && strings.HasSuffix(val, "'")) {
			val = val[1 : len(val)-1]
		}
		// Do not overwrite existing env vars
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing %s", key)
	}
	return v
}

// ANSI color helpers (no external deps)
func ansi(s, code string) string {
	return code + s + "\033[0m"
}

func header(s string) string     { return ansi(s, "\033[1;36m") } // bold cyan
func colorLabel(s string) string { return ansi(s, "\033[1;33m") } // bold yellow
func colorVal(s string) string   { return ansi(s, "\033[1;32m") } // bold green
func colorErr(s string) string   { return ansi(s, "\033[1;31m") } // bold red

func main() {
	// Prefer shell environment variables. If either required var is missing,
	// attempt to load a .env from the project root (walk-up) as a fallback.
	if os.Getenv("PLAUSIBLE_API_KEY") == "" || os.Getenv("PLAUSIBLE_TEST_SITE") == "" {
		loadDotEnv()
	}
	apiKey := mustEnv("PLAUSIBLE_API_KEY")
	siteID := mustEnv("PLAUSIBLE_TEST_SITE")

	client := plausible.NewClient(apiKey, nil)

	// -----------------------------
	// Example 1: Simple aggregate
	// -----------------------------
	fmt.Println()
	fmt.Println(header("== Aggregate (last 7 days) =="))
	dr := plausible.Preset("7d")
	q := plausible.NewAggregate(siteID, []string{"visitors", "pageviews"}, dr)
	resp, err := client.Query(context.Background(), q)
	if err != nil {
		log.Fatalf("query: %v", err)
	}
	fmt.Printf("Aggregate: got %d row(s)\n", len(resp.Results))

	// Print aggregate metrics for the first row (if any)
	if len(resp.Results) > 0 {
		row := resp.Results[0]
		fmt.Println(colorLabel("Aggregate metrics:"))
		for i := range row.Metrics {
			var name string
			if i < len(q.Metrics) {
				name = q.Metrics[i]
			} else {
				name = fmt.Sprintf("metric%d", i)
			}
			// Try int
			if v, err := row.MetricInt(i); err == nil {
				fmt.Printf("- %-15s %s\n", colorLabel(name+":"), colorVal(fmt.Sprintf("%d", v)))
				continue
			}
			// Try float (format to 2 decimals)
			if f, err := row.MetricFloat(i); err == nil {
				fmt.Printf("- %-15s %s\n", colorLabel(name+":"), colorVal(fmt.Sprintf("%.2f", f)))
				continue
			}
			// Try revenue
			if rev, err := row.MetricRevenue(i); err == nil {
				fmt.Printf("- %-15s %s\n", colorLabel(name+":"), colorVal(fmt.Sprintf("%s %s", rev.Short, rev.Currency)))
				continue
			}
			// Fallback: print raw JSON
			fmt.Printf("- %-15s %s\n", colorLabel(name+":"), colorVal(strings.TrimSpace(string(row.Metrics[i]))))
		}
	}

	// -----------------------------
	// Example 2: Realtime visitors
	// -----------------------------
	fmt.Println()
	fmt.Println(header("== Realtime (last 5 minutes) =="))
	n, err := client.RealtimeVisitors(context.Background(), siteID)
	if err != nil {
		log.Fatalf("realtime: %v", err)
	}
	fmt.Printf("Current visitors: %s\n", colorVal(fmt.Sprintf("%d", n)))

	// -----------------------------
	// Example 3: Timeseries
	// -----------------------------
	fmt.Println()
	fmt.Println(header("== Timeseries (daily, last 7 days) =="))
	dr2 := plausible.Preset("7d")
	q2 := plausible.NewTimeseries(siteID, []string{"visitors"}, dr2, "time:day", plausible.WithTimeLabels())
	resp2, err := client.Query(context.Background(), q2)
	if err != nil {
		log.Fatalf("timeseries: %v", err)
	}
	fmt.Printf("Timeseries: %d data points\n", len(resp2.Results))
	// Print date and visitor count (use dimensions for the date)
	for _, row := range resp2.Results {
		var date string
		if len(row.Dimensions) > 0 {
			date = row.Dimensions[0]
		} else {
			date = "<unknown date>"
		}
		visitors, _ := row.MetricInt(0)
		fmt.Printf("%s: %s visitors\n", date, colorVal(fmt.Sprintf("%d", visitors)))
	}
	// -----------------------------
	// Example 4: Custom range
	// -----------------------------
	fmt.Println()
	fmt.Println(header("== Custom range (last hour) =="))
	now := time.Now().UTC()
	start := now.Add(-time.Hour)
	dr3 := plausible.Range(start, now)
	q3 := plausible.NewAggregate(siteID, []string{"visitors"}, dr3)
	resp3, err := client.Query(context.Background(), q3)
	if err != nil {
		log.Fatalf("custom range query: %v", err)
	}

	// Print custom range summary
	fmt.Println()
	fmt.Println(header("Custom range results:"))
	fmt.Printf("Range: %s to %s\n", colorLabel(start.Format(time.RFC3339)), colorLabel(now.Format(time.RFC3339)))
	if len(resp3.Results) > 0 {
		fmt.Println(colorLabel("Rows:"))
		for idx, row := range resp3.Results {
			fmt.Println()
			fmt.Printf("%s %d\n", colorLabel("Row"), idx+1)
			if len(row.Dimensions) > 0 {
				fmt.Printf("%s %s\n", colorLabel("Dimensions:"), colorVal(strings.Join(row.Dimensions, ", ")))
			}
			// Print metrics for this row
			for i := range row.Metrics {
				var name string
				if i < len(q3.Metrics) {
					name = q3.Metrics[i]
				} else {
					name = fmt.Sprintf("metric%d", i)
				}
				if v, err := row.MetricInt(i); err == nil {
					fmt.Printf("- %-15s %s\n", colorLabel(name+":"), colorVal(fmt.Sprintf("%d", v)))
					continue
				}
				if f, err := row.MetricFloat(i); err == nil {
					fmt.Printf("- %-15s %s\n", colorLabel(name+":"), colorVal(fmt.Sprintf("%.2f", f)))
					continue
				}
				if rev, err := row.MetricRevenue(i); err == nil {
					fmt.Printf("- %-15s %s\n", colorLabel(name+":"), colorVal(fmt.Sprintf("%s %s", rev.Short, rev.Currency)))
					continue
				}
				fmt.Printf("- %-15s %s\n", colorLabel(name+":"), colorVal(strings.TrimSpace(string(row.Metrics[i]))))
			}
		}
	} else {
		fmt.Println(colorLabel("No results returned for the custom range."))
	}

	fmt.Println()
	fmt.Println(header("All examples finished."))
}
