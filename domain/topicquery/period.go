package topicquery

import (
	"slices"
	"strings"
	"time"
)

// Periods is TopTopic.periods.
var Periods = []string{"all", "yearly", "quarterly", "monthly", "weekly", "daily"}

// ValidatePeriod is TopTopic.validate_period.
func ValidatePeriod(p string) error {
	if !slices.Contains(Periods, p) {
		return &InvalidParameters{Message: "Invalid period. Valid periods are " + strings.Join(Periods, ", ")}
	}
	return nil
}

// DefaultPeriod is best_period_for's default: the category's
// default_top_period, else top_page_default_timeframe; a value that is not
// a period falls back to the site's.
func DefaultPeriod(categoryDefault *string, siteDefault string) string {
	p := siteDefault
	if categoryDefault != nil && *categoryDefault != "" {
		p = *categoryDefault
	}
	if !slices.Contains(Periods, p) {
		return siteDefault
	}
	return p
}

// BestPeriodsFor is ListController.best_periods_for: for an anonymous
// visitor (no previous visit) the default then all; otherwise every period
// the previous visit is recent enough for.
func BestPeriodsFor(previousVisit *time.Time, def string, now time.Time) []string {
	if previousVisit == nil {
		if def == "all" {
			return []string{"all"}
		}
		return []string{def, "all"}
	}
	d := *previousVisit
	day := 24 * time.Hour
	var out []string
	if d.After(now.Add(-8 * day)) {
		out = append(out, "daily")
	}
	if d.After(now.AddDate(0, -1, -7)) {
		out = append(out, "weekly")
	}
	if d.After(now.AddDate(0, -3, -21)) {
		out = append(out, "monthly")
	}
	if d.After(now.AddDate(-1, -1, 0)) {
		out = append(out, "quarterly")
	}
	if d.After(now.AddDate(-3, 0, 0)) {
		out = append(out, "yearly")
	}
	return append(out, "all")
}

// BestPeriod is best_period_with_topics_for || default: the first period
// whose top list fills a page (full reports it), else def.
func BestPeriod(periods []string, def string, full func(period string) (bool, error)) (string, error) {
	for _, p := range periods {
		ok, err := full(p)
		if err != nil {
			return "", err
		}
		if ok {
			return p, nil
		}
	}
	return def, nil
}
