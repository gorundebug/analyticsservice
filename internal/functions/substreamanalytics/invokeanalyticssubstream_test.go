package substreamanalytics

import (
	"context"
	"testing"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/stretchr/testify/require"

	"github.com/gorundebug/analyticsservice/internal/types"
)

type analyticsSubstreamFunc func(context.Context, *types.AnalyticsEvent, runtime.SubStreamCollector[*types.AnalyticsResult]) error

func (f analyticsSubstreamFunc) Consume(ctx context.Context, value *types.AnalyticsEvent, out runtime.SubStreamCollector[*types.AnalyticsResult]) error {
	return f(ctx, value, out)
}

func TestInvokeAnalyticsSubstream_Map(t *testing.T) {
	ctx := context.Background()
	value := &types.AnalyticsEvent{Key: "substream", Value: 7, Kind: "input"}
	result := &types.AnalyticsResult{Key: "substream", Total: 14, Kind: "substream"}
	calls := 0
	substream := analyticsSubstreamFunc(func(actualCtx context.Context, actual *types.AnalyticsEvent, out runtime.SubStreamCollector[*types.AnalyticsResult]) error {
		require.Equal(t, ctx, actualCtx)
		require.Same(t, value, actual)
		require.True(t, out.Out(actualCtx, result))
		return nil
	})
	_, err := MakeInvokeAnalyticsSubstream(ctx, nil, nil, nil)
	require.Error(t, err)
	_, err = MakeInvokeAnalyticsSubstream(ctx, nil, nil, &InvokeAnalyticsSubstreamDependencies{})
	require.Error(t, err)
	f, err := MakeInvokeAnalyticsSubstream(ctx, nil, nil, &InvokeAnalyticsSubstreamDependencies{
		AnalyzeAnalyticsSubstream: substream,
	})
	require.NoError(t, err)
	f.Map(ctx, nil, value, runtime.CollectFunc[*types.AnalyticsResult](func(actualCtx context.Context, actual *types.AnalyticsResult) {
		calls++
		require.Equal(t, ctx, actualCtx)
		require.Same(t, result, actual)
	}))
	require.Equal(t, 1, calls)
}
