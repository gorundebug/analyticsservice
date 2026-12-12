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

// AdvanceCycleAnalytics
type AdvanceCycleAnalytics struct{}

func (f *AdvanceCycleAnalytics) Map(ctx context.Context, _ runtime.Stream, value *types.AnalyticsEvent, out runtime.Collect[*types.AnalyticsEvent]) {
	next := *value
	next.Value++
	out.Out(ctx, &next)
}

// MakeAdvanceCycleAnalytics is instantiated once at application startup via its maker function.
// Fields of this struct are not protected by any synchronization — do not use
// shared mutable state here without external synchronization.
type AdvanceCycleAnalyticsDependencies struct{}

func MakeAdvanceCycleAnalytics(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *AdvanceCycleAnalyticsDependencies) (*AdvanceCycleAnalytics, error) {
	return &AdvanceCycleAnalytics{}, nil
}
