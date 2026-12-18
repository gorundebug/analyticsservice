package substreamanalytics

import (
	"context"
	"errors"
	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/analyticsservice/internal/types"
)

var _ transformation.MapFunction[*types.AnalyticsEvent, *types.AnalyticsResult] = (*InvokeAnalyticsSubstream)(nil)

// InvokeAnalyticsSubstream
type InvokeAnalyticsSubstream struct {
	substream runtime.SubStream[*types.AnalyticsEvent, *types.AnalyticsResult]
}

func (f *InvokeAnalyticsSubstream) Map(ctx context.Context, _ runtime.Stream, value *types.AnalyticsEvent, out runtime.Collect[*types.AnalyticsResult]) {
	if err := f.substream.Consume(ctx, value, runtime.SubStreamCollectorFunc[*types.AnalyticsResult](func(resultCtx context.Context, result *types.AnalyticsResult) bool {
		out.Out(resultCtx, result)
		return true
	})); err != nil {
		panic(err)
	}
}

// MakeInvokeAnalyticsSubstream is instantiated once at application startup via its maker function.
// Fields of this struct are not protected by any synchronization — do not use
// shared mutable state here without external synchronization.
type InvokeAnalyticsSubstreamDependencies struct {
	AnalyzeAnalyticsSubstream runtime.SubStream[*types.AnalyticsEvent, *types.AnalyticsResult]
}

func MakeInvokeAnalyticsSubstream(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, dependencies *InvokeAnalyticsSubstreamDependencies) (*InvokeAnalyticsSubstream, error) {
	if dependencies == nil || dependencies.AnalyzeAnalyticsSubstream == nil {
		return nil, errors.New("analytics SubStream is required")
	}
	return &InvokeAnalyticsSubstream{
		substream: dependencies.AnalyzeAnalyticsSubstream,
	}, nil
}
