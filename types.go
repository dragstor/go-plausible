package plausible

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Query is the payload sent to /api/v2/query.
//
// Prefer NewAggregate, NewTimeseries, NewBreakdown helpers for typical use.
type Query struct {
	SiteID     string      `json:"site_id"`
	DateRange  *DateRange  `json:"date_range"`
	Metrics    []string    `json:"metrics"`
	Dimensions []string    `json:"dimensions,omitempty"`
	Filters    []Filter    `json:"filters,omitempty"`
	OrderBy    []Order     `json:"order_by,omitempty"`
	Include    *Include    `json:"include,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

// Preset returns a DateRange that serializes to "7d", "month", "all", etc.
func Preset(v string) DateRange { return DateRange{preset: &v} }

// Range returns a DateRange [start, end] serialized in RFC3339 with timezone.
func Range(start, end time.Time) DateRange { return DateRange{start: &start, end: &end} }

// DayRange is a convenience for a whole ISO day [YYYY-MM-DD, YYYY-MM-DD].
func DayRange(startISODate, endISODate string) DateRange {
	return DateRange{startStr: &startISODate, endStr: &endISODate}
}

// DateRange serializes to either a string preset ("7d") or a 2-element array.
type DateRange struct {
	preset   *string
	start    *time.Time
	end      *time.Time
	startStr *string
	endStr   *string
}

// UnmarshalJSON supports both string presets and array formats for DateRange.
func (d *DateRange) UnmarshalJSON(data []byte) error {
	// Try string preset
	var preset string
	if err := json.Unmarshal(data, &preset); err == nil {
		d.preset = &preset
		d.start, d.end, d.startStr, d.endStr = nil, nil, nil, nil
		return nil
	}
	// Try RFC3339 time array
	var arr []string
	if err := json.Unmarshal(data, &arr); err == nil && len(arr) == 2 {
		// Try RFC3339 time
		if t0, err0 := time.Parse(time.RFC3339, arr[0]); err0 == nil {
			if t1, err1 := time.Parse(time.RFC3339, arr[1]); err1 == nil {
				d.start, d.end = &t0, &t1
				d.preset, d.startStr, d.endStr = nil, nil, nil
				return nil
			}
		}
		// Try ISO date
		d.startStr, d.endStr = &arr[0], &arr[1]
		d.preset, d.start, d.end = nil, nil, nil
		return nil
	}
	return fmt.Errorf("invalid DateRange: %s", string(data))
}

func (d *DateRange) MarshalJSON() ([]byte, error) {
	if d.preset != nil {
		return json.Marshal(*d.preset)
	}
	if d.start != nil && d.end != nil {
		return json.Marshal([]string{d.start.Format(time.RFC3339), d.end.Format(time.RFC3339)})
	}
	if d.startStr != nil && d.endStr != nil {
		return json.Marshal([]string{*d.startStr, *d.endStr})
	}
	return nil, fmt.Errorf("invalid DateRange")
}

// Include options. All fields optional.
type Include struct {
	Imports    *bool `json:"imports,omitempty"`
	TimeLabels *bool `json:"time_labels,omitempty"`
	TotalRows  *bool `json:"total_rows,omitempty"`
}

// Order describes ordering by metric (name) in a direction "asc" or "desc".
type Order struct {
	Metric string `json:"-"`
	Dir    string `json:"-"` // "asc" or "desc"
}

// MarshalJSON produces the wire format: ["visitors","desc"]
func (o Order) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{o.Metric, o.Dir})
}

// Pagination options (limit, offset).
type Pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// --- Filters ------------------------------------------------------------------

type Filter interface {
	isFilter()
	json.Marshaler
}

// SimpleFilter is [operator, dimension, clauses] (+ optional modifiers).
type SimpleFilter struct {
	Operator  string
	Dimension string
	Clauses   []string
	Modifiers map[string]any // e.g., {"case_sensitive": false}
}

func (SimpleFilter) isFilter() {}

func (f SimpleFilter) MarshalJSON() ([]byte, error) {
	parts := []any{f.Operator, f.Dimension, f.Clauses}
	if len(f.Modifiers) > 0 {
		parts = append(parts, f.Modifiers)
	}
	return json.Marshal(parts)
}

// String returns a concise textual representation used in docs and examples.
func (f SimpleFilter) String() string {
	op := f.Operator
	sym := op
	switch op {
	case "is":
		sym = "=="
	case "is_not":
		sym = "!="
	case "contains":
		sym = "=@"
	case "contains_not":
		sym = "!@"
	case "matches":
		sym = "=~"
	case "matches_not":
		sym = "!~"
	case "has_done":
		// Represent as has(dimension:values)
		vals := strings.Join(f.Clauses, ",")
		return "has(" + f.Dimension + ":" + vals + ")"
	case "has_not_done":
		vals := strings.Join(f.Clauses, ",")
		return "!has(" + f.Dimension + ":" + vals + ")"
	}
	vals := strings.Join(f.Clauses, ",")
	// contains maps to =@
	if sym == "=@" {
		return f.Dimension + "=@" + vals
	}
	return f.Dimension + sym + vals
}

// LogicalFilter combines filters with "and", "or", "not".
type LogicalFilter struct {
	Op      string
	Filters []Filter
}

func (LogicalFilter) isFilter() {}

func (lf LogicalFilter) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{lf.Op, lf.Filters})
}

// String renders logical filters using simple separators.
func (lf LogicalFilter) String() string {
	parts := make([]string, 0, len(lf.Filters))
	for _, f := range lf.Filters {
		parts = append(parts, fmt.Sprint(f))
	}
	switch lf.Op {
	case "and":
		return strings.Join(parts, ";")
	case "or":
		return strings.Join(parts, " || ")
	case "not":
		if len(parts) == 1 {
			return "not(" + parts[0] + ")"
		}
		return "not(" + strings.Join(parts, ";") + ")"
	default:
		return strings.Join(parts, ";")
	}
}

// Filter builders.

func Is(dimension string, values ...string) SimpleFilter {
	return SimpleFilter{Operator: "is", Dimension: dimension, Clauses: values}
}
func IsNot(dimension string, values ...string) SimpleFilter {
	return SimpleFilter{Operator: "is_not", Dimension: dimension, Clauses: values}
}
func Contains(dimension string, values ...string) SimpleFilter {
	return SimpleFilter{Operator: "contains", Dimension: dimension, Clauses: values}
}
func ContainsNot(dimension string, values ...string) SimpleFilter {
	return SimpleFilter{Operator: "contains_not", Dimension: dimension, Clauses: values}
}

// Metric represents a metric definition
type Metric struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

// Dimension represents a dimension definition
type Dimension struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

// Event represents an event definition
type Event struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Goal represents a goal definition
type Goal struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// FilterDefinition represents a filter definition
type FilterDefinition struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

// MetricsResponse represents the response from /api/v2/metrics
type MetricsResponse struct {
	Metrics []Metric `json:"metrics"`
}

// DimensionsResponse represents the response from /api/v2/dimensions
type DimensionsResponse struct {
	Dimensions []Dimension `json:"dimensions"`
}

// EventsResponse represents the response from /api/v2/events
type EventsResponse struct {
	Events []Event `json:"events"`
}

// GoalsResponse represents the response from /api/v2/goals
type GoalsResponse struct {
	Goals []Goal `json:"goals"`
}

// FiltersResponse represents the response from /api/v2/filters
type FiltersResponse struct {
	Filters []FilterDefinition `json:"filters"`
}

func Matches(dimension string, patterns ...string) SimpleFilter {
	return SimpleFilter{Operator: "matches", Dimension: dimension, Clauses: patterns}
}
func MatchesNot(dimension string, patterns ...string) SimpleFilter {
	return SimpleFilter{Operator: "matches_not", Dimension: dimension, Clauses: patterns}
}

// Behavioral (session-scoped) filters:

func HasDone(dimension string, values ...string) SimpleFilter {
	return SimpleFilter{Operator: "has_done", Dimension: dimension, Clauses: values}
}
func HasNotDone(dimension string, values ...string) SimpleFilter {
	return SimpleFilter{Operator: "has_not_done", Dimension: dimension, Clauses: values}
}

func And(filters ...Filter) LogicalFilter { return LogicalFilter{Op: "and", Filters: filters} }
func Or(filters ...Filter) LogicalFilter  { return LogicalFilter{Op: "or", Filters: filters} }
func Not(filter Filter) LogicalFilter     { return LogicalFilter{Op: "not", Filters: []Filter{filter}} }

// --- Response -----------------------------------------------------------------

type Revenue struct {
	Value    float64 `json:"value"`
	Currency string  `json:"currency"`
	Short    string  `json:"short"`
	Long     string  `json:"long"`
}

type Response struct {
	Results []Row          `json:"results"`
	Meta    map[string]any `json:"meta"`
	Query   map[string]any `json:"query"`
}

type Row struct {
	Metrics    []json.RawMessage `json:"metrics"`
	Dimensions []string          `json:"dimensions"`
}

func (r Row) MetricFloat(i int) (float64, error) {
	if i < 0 || i >= len(r.Metrics) {
		return 0, fmt.Errorf("metric index out of range")
	}
	var f float64
	if err := json.Unmarshal(r.Metrics[i], &f); err == nil {
		return f, nil
	}
	var iv int64
	if err := json.Unmarshal(r.Metrics[i], &iv); err == nil {
		return float64(iv), nil
	}
	return 0, fmt.Errorf("metric[%d] is not a number", i)
}

func (r Row) MetricInt(i int) (int64, error) {
	if i < 0 || i >= len(r.Metrics) {
		return 0, fmt.Errorf("metric index out of range")
	}
	var iv int64
	if err := json.Unmarshal(r.Metrics[i], &iv); err == nil {
		return iv, nil
	}
	var f float64
	if err := json.Unmarshal(r.Metrics[i], &f); err == nil {
		return int64(f), nil
	}
	return 0, fmt.Errorf("metric[%d] is not an integer", i)
}

func (r Row) MetricRevenue(i int) (*Revenue, error) {
	if i < 0 || i >= len(r.Metrics) {
		return nil, fmt.Errorf("metric index out of range")
	}
	var rev Revenue
	if err := json.Unmarshal(r.Metrics[i], &rev); err != nil {
		return nil, err
	}
	return &rev, nil
}
