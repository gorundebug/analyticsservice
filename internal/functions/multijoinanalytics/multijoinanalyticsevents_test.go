package multijoinanalytics

import (
	"context"
	"testing"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/stretchr/testify/require"

	"github.com/gorundebug/analyticsservice/internal/types"
)

func TestMultiJoinAnalyticsEvents_MultiJoin(t *testing.T) {
	f := &MultiJoinAnalyticsEvents{}
	ctx := context.Background()
	var collected []*types.AnalyticsResult
	out := runtime.CollectFunc[*types.AnalyticsResult](func(actualCtx context.Context, value *types.AnalyticsResult) {
		require.Equal(t, ctx, actualCtx)
		collected = append(collected, value)
	})
	orders := []any{&types.AnalyticsEvent{Key: "order-1", Value: 10, Kind: "order"}}
	payments := []any{&types.AnalyticsEvent{Key: "order-1", Value: 20, Kind: "payment"}}
	shipments := []any{&types.AnalyticsEvent{Key: "order-1", Value: 30, Kind: "shipment"}}
	require.False(t, f.MultiJoin(ctx, nil, "order-1", [][]any{orders, payments}, out, nil))
	require.False(t, f.MultiJoin(ctx, nil, "order-1", [][]any{orders, payments, {"invalid"}}, out, nil))
	require.Empty(t, collected)
	require.True(t, f.MultiJoin(ctx, nil, "order-1", [][]any{orders, payments, shipments}, out, nil))
	require.Equal(t, []*types.AnalyticsResult{{Key: "order-1", Total: 60, Kind: "multi"}}, collected)
}
