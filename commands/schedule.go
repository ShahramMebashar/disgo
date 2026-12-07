package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/services"
	storesettings "app/store/settings"
	"app/store/stats"
)

// Schedule registers scheduled work.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("about-stats", RefreshAboutStats).EveryThirtyMinutes()
}

// RefreshAboutStats is Jobs::AboutStats: About.refresh_stats.
func RefreshAboutStats(ctx context.Context) error {
	snap, err := storesettings.Current(ctx, services.From(ctx).BaseURL)
	if err != nil {
		return err
	}
	return stats.Refresh(ctx, snap.Settings())
}
