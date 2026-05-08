package farm

import (
	"testing"
	"time"

	"farmgame/internal/domain"
)

func TestVisibleState(t *testing.T) {
	now := time.Date(2026, 5, 8, 12, 0, 0, 0, time.UTC)
	cropID := "crop_carrot"
	matureAt := now.Add(time.Hour)
	witherAt := now.Add(2 * time.Hour)

	plot := domain.FarmPlot{CropID: &cropID, MatureAt: &matureAt, WitherAt: &witherAt}
	if got := VisibleState(plot, now); got != PlotStateGrowing {
		t.Fatalf("expected growing, got %d", got)
	}

	plot.MatureAt = ptrTime(now.Add(-time.Minute))
	if got := VisibleState(plot, now); got != PlotStateMature {
		t.Fatalf("expected mature, got %d", got)
	}

	plot.WitherAt = ptrTime(now.Add(-time.Minute))
	if got := VisibleState(plot, now); got != PlotStateWither {
		t.Fatalf("expected wither, got %d", got)
	}
}

func ptrTime(v time.Time) *time.Time {
	return &v
}

func TestReduceGrowthTimeClampsMatureAtToNow(t *testing.T) {
	now := time.Date(2026, 5, 8, 12, 0, 0, 0, time.UTC)
	matureAt := now.Add(30 * time.Minute)
	witherAt := now.Add(2 * time.Hour)

	gotMatureAt, gotWitherAt := reduceGrowthTime(matureAt, witherAt, time.Hour, now)
	if !gotMatureAt.Equal(now) {
		t.Fatalf("expected matureAt to clamp to now, got %s", gotMatureAt)
	}
	if gotWitherAt.Before(gotMatureAt) {
		t.Fatalf("expected witherAt after matureAt")
	}
}

func TestCalculateStealYield(t *testing.T) {
	if got := calculateStealYield(100, 100, 1000); got != 10 {
		t.Fatalf("expected 10, got %d", got)
	}
	if got := calculateStealYield(100, 5, 1000); got != 5 {
		t.Fatalf("expected remaining yield cap, got %d", got)
	}
	if got := calculateStealYield(1, 1, 1000); got != 1 {
		t.Fatalf("expected minimum one yield, got %d", got)
	}
}

func TestStatusCodeForStealErrors(t *testing.T) {
	status, code := StatusCode(ErrStealLimitExceeded)
	if status != 400 || code != "steal_limit_exceeded" {
		t.Fatalf("expected steal_limit_exceeded 400, got status=%d code=%s", status, code)
	}

	status, code = StatusCode(ErrNotFriends)
	if status != 403 || code != "not_friends" {
		t.Fatalf("expected not_friends 403, got status=%d code=%s", status, code)
	}
}
