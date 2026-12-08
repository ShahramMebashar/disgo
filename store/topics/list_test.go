package topics

import (
	"context"
	"errors"
	"testing"
)

// TopPeriod becomes part of a column name, so anything but a period is
// refused before a query is built.
func TestListRefusesUnknownTopPeriod(t *testing.T) {
	ctx := context.Background()
	if _, err := List(ctx, ListQuery{TopPeriod: "yearly_score > 0) or (true", PerPage: 30}); !errors.Is(err, ErrInvalidTopPeriod) {
		t.Errorf("List err = %v, want ErrInvalidTopPeriod", err)
	}
	if _, err := TopPeriodFull(ctx, "all_score; --", 0, 30); !errors.Is(err, ErrInvalidTopPeriod) {
		t.Errorf("TopPeriodFull err = %v, want ErrInvalidTopPeriod", err)
	}
}
