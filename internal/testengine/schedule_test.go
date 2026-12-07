package testengine

import (
	"context"
	"testing"
	"time"
)

func TestReleaseSchedulesGoTestAlongsideOrderedGates(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	goStarted := make(chan struct{})
	firstDone := make(chan struct{})
	tests := []TestCase{{ID: "GO-001"}, {ID: "first"}, {ID: "second"}, {ID: "last"}}
	cfg := Config{Profile: ProfileRelease, Concurrency: 4}
	results := scheduleCases(ctx, cfg, tests, func(ctx context.Context, _ Config, tc TestCase) Result {
		switch tc.ID {
		case "GO-001":
			close(goStarted)
			<-ctx.Done()
			return Result{ID: tc.ID, Status: Fail, Reason: ctx.Err().Error()}
		case "first":
			select {
			case <-goStarted:
			case <-ctx.Done():
			}
			close(firstDone)
			return Result{ID: tc.ID, Status: Fail, TimedOut: true}
		case "second":
			select {
			case <-firstDone:
			default:
				t.Error("second gate started before first completed")
			}
			cancel()
		}
		return Result{ID: tc.ID, Status: Fail, ExitCode: 17}
	})
	wantIDs := []string{"GO-001", "first", "second", "ENGINE-001"}
	if len(results) != len(wantIDs) {
		t.Fatalf("unexpected results: %+v", results)
	}
	for i, id := range wantIDs {
		if results[i].ID != id || results[i].Status != Fail {
			t.Fatalf("result %d = %+v", i, results[i])
		}
	}
	if results[0].Reason != context.Canceled.Error() || !results[1].TimedOut || results[2].ExitCode != 17 || results[3].Reason != context.Canceled.Error() {
		t.Fatalf("lost failure details: %+v", results)
	}
}

func TestSerialProfilesStopAfterCanceledGoTest(t *testing.T) {
	for _, cfg := range []Config{
		{Profile: ProfileRelease, Concurrency: 1},
		{Profile: ProfileFull, Concurrency: 4},
		{Profile: ProfileSmoke, Concurrency: 4},
		{Profile: ProfileManual, Concurrency: 4},
	} {
		t.Run(cfg.Profile, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			tests := []TestCase{{ID: "GO-001"}, {ID: "next"}}
			results := scheduleCases(ctx, cfg, tests, func(_ context.Context, _ Config, tc TestCase) Result {
				if tc.ID == "GO-001" {
					cancel()
				}
				return Result{ID: tc.ID, Status: Pass}
			})
			if len(results) != 2 || results[0].ID != "GO-001" || results[1].ID != "ENGINE-001" || results[1].Status != Fail {
				t.Fatalf("serial execution ran past cancellation: %+v", results)
			}
		})
	}
}
