package plausible

import "strings"

// NewAggregate creates a Query without dimensions (totals over a period).
func NewAggregate(siteID string, metrics []string, dr DateRange, opts ...QueryOpt) Query {
	q := Query{
		SiteID:    siteID,
		Metrics:   metrics,
		DateRange: &dr,
	}
	for _, o := range opts {
		o(&q)
	}
	return q
}

// NewTimeseries builds a query grouped by time (defaults to "time" dimension).
// If timeDimension is empty, "time" is used; otherwise pass "time:day", "time:hour", etc.
func NewTimeseries(siteID string, metrics []string, dr DateRange, timeDimension string, opts ...QueryOpt) Query {
	if strings.TrimSpace(timeDimension) == "" {
		timeDimension = "time"
	}
	q := Query{
		SiteID:     siteID,
		Metrics:    metrics,
		DateRange:  &dr,
		Dimensions: []string{timeDimension},
	}
	for _, o := range opts {
		o(&q)
	}
	return q
}

// NewBreakdown builds a query grouped by one or more dimensions (e.g., country, page, goal).
func NewBreakdown(siteID string, metrics []string, dr DateRange, dimensions []string, opts ...QueryOpt) Query {
	q := Query{
		SiteID:     siteID,
		Metrics:    metrics,
		DateRange:  &dr,
		Dimensions: append([]string{}, dimensions...),
	}
	for _, o := range opts {
		o(&q)
	}
	return q
}

// --- Query options ------------------------------------------------------------

type QueryOpt func(*Query)

func WithFilters(filters ...Filter) QueryOpt {
	return func(q *Query) {
		q.Filters = append(q.Filters, filters...)
	}
}

func WithOrder(metric, dir string) QueryOpt {
	return func(q *Query) {
		q.OrderBy = append(q.OrderBy, Order{Metric: metric, Dir: dir})
	}
}

func WithTimeLabels() QueryOpt {
	return func(q *Query) {
		if q.Include == nil {
			q.Include = &Include{}
		}
		t := true
		q.Include.TimeLabels = &t
	}
}

func WithImports() QueryOpt {
	return func(q *Query) {
		if q.Include == nil {
			q.Include = &Include{}
		}
		t := true
		q.Include.Imports = &t
	}
}

func WithTotalRows() QueryOpt {
	return func(q *Query) {
		if q.Include == nil {
			q.Include = &Include{}
		}
		t := true
		q.Include.TotalRows = &t
	}
}

func WithPagination(limit, offset int) QueryOpt {
	return func(q *Query) {
		q.Pagination = &Pagination{Limit: limit, Offset: offset}
	}
}

func WithDimensions(dimensions ...string) QueryOpt {
	return func(q *Query) {
		q.Dimensions = append([]string{}, dimensions...)
	}
}
