package multijoinanalytics

import (
	"context"
	"testing"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/datastruct"
	"github.com/stretchr/testify/require"

	"github.com/gorundebug/analyticsservice/internal/types"
)

func TestKeyShipmentsForMultiJoin_KeyBy(t *testing.T) {
	ctx := context.Background()
	value := &types.AnalyticsEvent{Key: "order-1", Value: 12, Kind: "event"}
	calls := 0
	out := runtime.CollectFunc[datastruct.KeyValue[string, *types.AnalyticsEvent]](func(actualCtx context.Context, result datastruct.KeyValue[string, *types.AnalyticsEvent]) {
		calls++
		require.Equal(t, ctx, actualCtx)
		require.Equal(t, value.Key, result.Key)
		require.Same(t, value, result.Value)
	})
	(&KeyShipmentsForMultiJoin{}).KeyBy(ctx, nil, value, out)
	require.Equal(t, 1, calls)
}
