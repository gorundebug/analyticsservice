package joinanalytics

import (
	"context"
	"testing"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/stretchr/testify/require"

	"github.com/gorundebug/analyticsservice/internal/types"
)

func TestJoinOrderPaymentAnalytics_Join(t *testing.T) {
	f := &JoinOrderPaymentAnalytics{}
	ctx := context.Background()
	var collected []*types.AnalyticsResult
	out := runtime.CollectFunc[*types.AnalyticsResult](func(actualCtx context.Context, value *types.AnalyticsResult) {
		require.Equal(t, ctx, actualCtx)
		collected = append(collected, value)
	})
	orders := []*types.AnalyticsEvent{{Key: "order-1", Value: 10, Kind: "order"}}
	payments := []*types.AnalyticsEvent{{Key: "order-1", Value: 20, Kind: "payment"}}
	require.False(t, f.Join(ctx, nil, "order-1", orders, nil, out, nil))
	require.False(t, f.Join(ctx, nil, "order-1", nil, payments, out, nil))
	require.Empty(t, collected)
	require.True(t, f.Join(ctx, nil, "order-1", orders, payments, out, nil))
	require.Equal(t, []*types.AnalyticsResult{{Key: "order-1", Total: 30, Kind: "join"}}, collected)
}
