package substreamanalytics

import (
	"context"
	"testing"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/stretchr/testify/require"

	"github.com/gorundebug/analyticsservice/internal/types"
)

func TestBuildSubstreamAnalyticsResult_Map(t *testing.T) {
	ctx := context.Background()
	value := &types.AnalyticsEvent{Key: "substream", Value: 7, Kind: "input"}
	var collected []*types.AnalyticsResult
	out := runtime.CollectFunc[*types.AnalyticsResult](func(actualCtx context.Context, result *types.AnalyticsResult) {
		require.Equal(t, ctx, actualCtx)
		collected = append(collected, result)
	})
	(&BuildSubstreamAnalyticsResult{}).Map(ctx, nil, value, out)
	require.Equal(t, []*types.AnalyticsResult{{Key: "substream", Total: 14, Kind: "substream"}}, collected)
	require.Equal(t, 7, value.Value)
}
