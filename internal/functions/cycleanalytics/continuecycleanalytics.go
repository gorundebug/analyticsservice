package cycleanalytics

import (
	"context"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/analyticsservice/internal/types"
)

var _ transformation.FilterFunction[*types.AnalyticsEvent] = (*ContinueCycleAnalytics)(nil)

// ContinueCycleAnalytics has this behaviour:
//
// Keep intermediate analytics events whose cycle counter is below three.
type ContinueCycleAnalytics struct{}

func (f *ContinueCycleAnalytics) Filter(_ context.Context, _ runtime.Stream, value *types.AnalyticsEvent) bool {
	return value.Value < 3
}

// ContinueCycleAnalyticsDependencies contains application-owned dependencies for this maker.
type ContinueCycleAnalyticsDependencies struct{}

// MakeContinueCycleAnalytics is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeContinueCycleAnalytics(ctx context.Context, cfg *runtimecfg.FilterStreamConfig, env environment.ServiceEnvironment, _ *ContinueCycleAnalyticsDependencies) (*ContinueCycleAnalytics, error) {
	return &ContinueCycleAnalytics{}, nil
}
