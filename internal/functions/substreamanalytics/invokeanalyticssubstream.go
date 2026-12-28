package substreamanalytics

import (
	"context"
	"errors"
	"fmt"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/analyticsservice/internal/types"
)

var _ transformation.MapFunction[*types.AnalyticsEvent, *types.AnalyticsResult] = (*InvokeAnalyticsSubstream)(nil)

// InvokeAnalyticsSubstream has this behaviour:
//
// Invoke the service-local analytics SubStream and emit its returned result.
type InvokeAnalyticsSubstream struct {
	substream runtime.SubStream[*types.AnalyticsEvent, *types.AnalyticsResult]
}

func (f *InvokeAnalyticsSubstream) Map(ctx context.Context, _ runtime.Stream, value *types.AnalyticsEvent, out runtime.Collect[*types.AnalyticsResult]) {
	if err := f.substream.Consume(ctx, value, runtime.SubStreamCollectorFunc[*types.AnalyticsResult](func(resultCtx context.Context, result *types.AnalyticsResult) bool {
		out.Out(resultCtx, result)
		return true
	})); err != nil {
		panic(fmt.Errorf("invoke analytics SubStream: %w", err))
	}
}

// InvokeAnalyticsSubstreamDependencies contains application-owned dependencies for this maker.
type InvokeAnalyticsSubstreamDependencies struct {
	AnalyzeAnalyticsSubstream runtime.SubStream[*types.AnalyticsEvent, *types.AnalyticsResult]
}

// MakeInvokeAnalyticsSubstream is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeInvokeAnalyticsSubstream(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, dependencies *InvokeAnalyticsSubstreamDependencies) (*InvokeAnalyticsSubstream, error) {
	if dependencies == nil || dependencies.AnalyzeAnalyticsSubstream == nil {
		return nil, errors.New("analytics SubStream is required")
	}
	return &InvokeAnalyticsSubstream{
		substream: dependencies.AnalyzeAnalyticsSubstream,
	}, nil
}
