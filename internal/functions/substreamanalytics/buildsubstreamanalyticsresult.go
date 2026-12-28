package substreamanalytics

import (
	"context"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/analyticsservice/internal/types"
)

var _ transformation.MapFunction[*types.AnalyticsEvent, *types.AnalyticsResult] = (*BuildSubstreamAnalyticsResult)(nil)

// BuildSubstreamAnalyticsResult has this behaviour:
//
// Return a substream analytics result that keeps the event key and has twice the event value as its total.
type BuildSubstreamAnalyticsResult struct{}

func (f *BuildSubstreamAnalyticsResult) Map(ctx context.Context, _ runtime.Stream, value *types.AnalyticsEvent, out runtime.Collect[*types.AnalyticsResult]) {
	out.Out(ctx, &types.AnalyticsResult{
		Key:   value.Key,
		Total: value.Value * 2,
		Kind:  "substream",
	})
}

// BuildSubstreamAnalyticsResultDependencies contains application-owned dependencies for this maker.
type BuildSubstreamAnalyticsResultDependencies struct{}

// MakeBuildSubstreamAnalyticsResult is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeBuildSubstreamAnalyticsResult(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *BuildSubstreamAnalyticsResultDependencies) (*BuildSubstreamAnalyticsResult, error) {
	return &BuildSubstreamAnalyticsResult{}, nil
}
