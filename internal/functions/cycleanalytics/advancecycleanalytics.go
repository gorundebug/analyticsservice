package cycleanalytics

import (
	"context"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/analyticsservice/internal/types"
)

var _ transformation.MapFunction[*types.AnalyticsEvent, *types.AnalyticsEvent] = (*AdvanceCycleAnalytics)(nil)

// AdvanceCycleAnalytics has this behaviour:
//
// Increment the cycle counter while preserving the analytics event identity.
type AdvanceCycleAnalytics struct{}

func (f *AdvanceCycleAnalytics) Map(ctx context.Context, _ runtime.Stream, value *types.AnalyticsEvent, out runtime.Collect[*types.AnalyticsEvent]) {
	next := *value
	next.Value++
	out.Out(ctx, &next)
}

// AdvanceCycleAnalyticsDependencies contains application-owned dependencies for this maker.
type AdvanceCycleAnalyticsDependencies struct{}

// MakeAdvanceCycleAnalytics is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeAdvanceCycleAnalytics(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *AdvanceCycleAnalyticsDependencies) (*AdvanceCycleAnalytics, error) {
	return &AdvanceCycleAnalytics{}, nil
}
