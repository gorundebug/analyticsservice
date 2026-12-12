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

// CompleteCycleAnalytics
type CompleteCycleAnalytics struct{}

func (f *CompleteCycleAnalytics) Filter(_ context.Context, _ runtime.Stream, value *types.AnalyticsEvent) bool {
	return value.Value >= 3
}

// MakeCompleteCycleAnalytics is instantiated once at application startup via its maker function.
// Fields of this struct are not protected by any synchronization — do not use
// shared mutable state here without external synchronization.
type CompleteCycleAnalyticsDependencies struct{}

func MakeCompleteCycleAnalytics(ctx context.Context, cfg *runtimecfg.FilterStreamConfig, env environment.ServiceEnvironment, _ *CompleteCycleAnalyticsDependencies) (*CompleteCycleAnalytics, error) {
	return &CompleteCycleAnalytics{}, nil
}
