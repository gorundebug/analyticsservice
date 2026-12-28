package multijoinanalytics

import (
	"context"
	"errors"
	"testing"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/runtime/environment/log"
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

type joinEnvironment struct {
	environment.ServiceEnvironment
	logger errorLogger
}

func (e *joinEnvironment) Log() log.Logger { return &e.logger }

// errorLogger records the errors passed to Error.
type errorLogger struct {
	log.NoopLogger
	errors []error
}

func (l *errorLogger) Error(_ context.Context, _ string, fields ...log.Field) {
	for _, field := range fields {
		if err := field.ErrorVal(); err != nil {
			l.errors = append(l.errors, err)
		}
	}
}

func TestMultiJoinAnalyticsEvents_StorageFailure(t *testing.T) {
	env := &joinEnvironment{}
	f, err := MakeMultiJoinAnalyticsEvents(t.Context(), nil, env, nil)
	require.NoError(t, err)
	out := runtime.CollectFunc[*types.AnalyticsResult](func(context.Context, *types.AnalyticsResult) {
		t.Fatal("a failed join must not emit a result")
	})
	failure := errors.New("join storage is unavailable")
	require.False(t, f.MultiJoin(t.Context(), nil, "order-1", nil, out, failure))
	require.Equal(t, []error{failure}, env.logger.errors)
}
