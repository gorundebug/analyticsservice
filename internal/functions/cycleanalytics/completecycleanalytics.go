package cycleanalytics

import (
	"context"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/analyticsservice/internal/types"
)

var _ transformation.FilterFunction[*types.AnalyticsEvent] = (*CompleteCycleAnalytics)(nil)

// CompleteCycleAnalytics has this behaviour:
//
// Keep the terminal analytics event once its cycle counter reaches three.
type CompleteCycleAnalytics struct{}

func (f *CompleteCycleAnalytics) Filter(_ context.Context, _ runtime.Stream, value *types.AnalyticsEvent) bool {
	return value.Value >= 3
}

// CompleteCycleAnalyticsDependencies contains application-owned dependencies for this maker.
type CompleteCycleAnalyticsDependencies struct{}

// MakeCompleteCycleAnalytics is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeCompleteCycleAnalytics(ctx context.Context, cfg *runtimecfg.FilterStreamConfig, env environment.ServiceEnvironment, _ *CompleteCycleAnalyticsDependencies) (*CompleteCycleAnalytics, error) {
	return &CompleteCycleAnalytics{}, nil
}
