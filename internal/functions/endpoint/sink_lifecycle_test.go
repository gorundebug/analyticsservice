package endpoint

import (
	"context"
	"testing"

	"github.com/gorundebug/servicelib/datasink/localsink"
	"github.com/gorundebug/servicelib/runtime"
	cfg "github.com/gorundebug/servicelib/runtime/config"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/stretchr/testify/require"

	"github.com/gorundebug/analyticsservice/internal/types"
)

func checkTerminalSink[S, T any, H localsink.EndpointHandler[S, T, error], D any](t *testing.T, maker func(context.Context, *cfg.CustomEndpointConfig, environment.ServiceEnvironment, *D) (H, error), valid, invalid T) {
	t.Helper()
	ctx := t.Context()
	stream := mappingStream[T]{}
	handler, err := maker(ctx, &cfg.CustomEndpointConfig{}, stream.GetEnvironment(), nil)
	require.NoError(t, err)
	out := runtime.CollectFunc[error](func(context.Context, error) { t.Fatal("terminal sink must not emit a result") })
	work, state, err := handler.BeginRequest(ctx, stream)
	require.NoError(t, err)
	require.Equal(t, ctx, work)
	require.NoError(t, handler.ConsumeMessage(work, stream, state, valid, out))
	handler.EndRequest(work, stream, nil, state)
	work, state, err = handler.BeginRequest(ctx, stream)
	require.NoError(t, err)
	err = handler.ConsumeMessage(work, stream, state, invalid, out)
	require.Error(t, err)
	handler.EndRequest(work, stream, err, state)
}

func TestAnalyticsTerminalSinksValidateResults(t *testing.T) {
	t.Run("cycle", func(t *testing.T) {
		checkTerminalSink[CycleAnalyticsResultSinkHandlerState](t, MakeCycleAnalyticsResultSink, &types.AnalyticsEvent{
			Key:   "cycle",
			Kind:  "cycle",
			Value: 3,
		}, &types.AnalyticsEvent{
			Key:   "cycle",
			Kind:  "cycle",
			Value: 2,
		})
	})
	t.Run("high-value", func(t *testing.T) {
		checkTerminalSink[HighValueAnalyticsSinkHandlerState](t, MakeHighValueAnalyticsSink, &types.AnalyticsResult{
			Key:   "high-value",
			Kind:  "multi",
			Total: 60,
		}, &types.AnalyticsResult{
			Key:   "standard",
			Kind:  "multi",
			Total: 6,
		})
	})
	t.Run("standard", func(t *testing.T) {
		checkTerminalSink[StandardAnalyticsSinkHandlerState](t, MakeStandardAnalyticsSink, &types.AnalyticsResult{
			Key:   "standard",
			Kind:  "multi",
			Total: 6,
		}, &types.AnalyticsResult{
			Key:   "standard",
			Kind:  "multi",
			Total: 60,
		})
	})
	t.Run("join", func(t *testing.T) {
		checkTerminalSink[JoinedAnalyticsSinkHandlerState](t, MakeJoinedAnalyticsSink, &types.AnalyticsResult{
			Key:   "high-value",
			Kind:  "join",
			Total: 30,
		}, &types.AnalyticsResult{
			Key:   "high-value",
			Kind:  "multi",
			Total: 30,
		})
		checkTerminalSink[JoinedAnalyticsSinkHandlerState](t, MakeJoinedAnalyticsSink, &types.AnalyticsResult{
			Key:   "standard",
			Kind:  "join",
			Total: 3,
		}, &types.AnalyticsResult{
			Key:   "standard",
			Kind:  "join",
			Total: 4,
		})
	})
	t.Run("substream", func(t *testing.T) {
		checkTerminalSink[SubstreamAnalyticsResultSinkHandlerState](t, MakeSubstreamAnalyticsResultSink, &types.AnalyticsResult{
			Key:   "substream",
			Kind:  "substream",
			Total: 14,
		}, &types.AnalyticsResult{
			Key:   "substream",
			Kind:  "substream",
			Total: 7,
		})
	})
}
