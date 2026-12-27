package endpoint

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gorundebug/servicelib/datasource/localsource"
	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/runtime/environment/log"

	"github.com/gorundebug/analyticsservice/internal/types"
)

type mappingEnvironment struct{ environment.ServiceEnvironment }

func (mappingEnvironment) Log() log.Logger { return log.NoopLogger{} }

type mappingStream[T any] struct {
	runtime.TypedSerializedStream[T]
}

func (mappingStream[T]) GetEnvironment() environment.ServiceEnvironment { return mappingEnvironment{} }

type localSource[S any] interface {
	Start(context.Context, runtime.Consumer[*types.AnalyticsEvent]) error
	Stop(context.Context)
	BeginRequest(context.Context, localsource.StreamContext[*types.AnalyticsEvent, any, error]) (context.Context, S, error)
	ConsumeMessage(context.Context, localsource.StreamContext[*types.AnalyticsEvent, any, error], S, *types.AnalyticsEvent, localsource.ResultContext[S, *types.AnalyticsEvent, any, error]) error
	EndRequest(context.Context, localsource.StreamContext[*types.AnalyticsEvent, any, error], error, S)
}

type localResult[S any] struct {
	localsource.ResultContext[S, *types.AnalyticsEvent, any, error]
	completed bool
}

func (r *localResult[S]) Done() { r.completed = true }

func checkProducer[S any](t *testing.T, source localSource[S], expected []*types.AnalyticsEvent) {
	t.Helper()
	ctx := t.Context()
	var produced []*types.AnalyticsEvent
	require.NoError(t, source.Start(ctx, runtime.ConsumerFunc[*types.AnalyticsEvent](func(actual context.Context, value *types.AnalyticsEvent) {
		require.Equal(t, ctx, actual)
		produced = append(produced, value)
	})))
	require.Equal(t, expected, produced)
	source.Stop(ctx)

	result := &localResult[S]{}
	var collected []*types.AnalyticsEvent
	sc := runtime.MakeStreamContext[*types.AnalyticsEvent, any, error](mappingStream[*types.AnalyticsEvent]{}, nil,
		runtime.CollectFunc[*types.AnalyticsEvent](func(actual context.Context, value *types.AnalyticsEvent) {
			require.Equal(t, ctx, actual)
			require.False(t, result.completed)
			collected = append(collected, value)
		}), runtime.CollectFunc[error](func(_ context.Context, err error) { t.Fatalf("unexpected error: %v", err) }))
	work, state, err := source.BeginRequest(ctx, sc)
	require.NoError(t, err)
	value := &types.AnalyticsEvent{Key: "sample", Value: 42, Kind: "event"}
	require.NoError(t, source.ConsumeMessage(work, sc, state, value, result))
	require.Equal(t, []*types.AnalyticsEvent{value}, collected)
	require.True(t, result.completed)
	source.EndRequest(work, sc, nil, state)
}

func TestAnalyticsOrdersSource(t *testing.T) {
	checkProducer(t, &AnalyticsOrdersSource{}, []*types.AnalyticsEvent{
		{Key: "high-value", Value: 10, Kind: "order"}, {Key: "standard", Value: 1, Kind: "order"},
	})
}
func TestAnalyticsPaymentsSource(t *testing.T) {
	checkProducer(t, &AnalyticsPaymentsSource{}, []*types.AnalyticsEvent{
		{Key: "high-value", Value: 20, Kind: "payment"}, {Key: "standard", Value: 2, Kind: "payment"},
	})
}
func TestAnalyticsShipmentsSource(t *testing.T) {
	checkProducer(t, &AnalyticsShipmentsSource{}, []*types.AnalyticsEvent{
		{Key: "high-value", Value: 30, Kind: "shipment"}, {Key: "standard", Value: 3, Kind: "shipment"},
	})
}
func TestCycleAnalyticsInputSource(t *testing.T) {
	checkProducer(t, &CycleAnalyticsInputSource{}, []*types.AnalyticsEvent{{Key: "cycle", Value: 0, Kind: "cycle"}})
}
func TestSubstreamAnalyticsInputSource(t *testing.T) {
	checkProducer(t, &SubstreamAnalyticsInputSource{}, []*types.AnalyticsEvent{{Key: "substream", Value: 7, Kind: "input"}})
}
