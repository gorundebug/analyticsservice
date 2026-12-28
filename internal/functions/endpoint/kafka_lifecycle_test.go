package endpoint

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/gorundebug/model_go/pkg/types"
	kafka "github.com/gorundebug/servicelib/datasource/kafka"
	"github.com/gorundebug/servicelib/runtime"
	cfg "github.com/gorundebug/servicelib/runtime/config"
	"github.com/stretchr/testify/require"
)

type orderResultContext struct {
	key      string
	callback kafka.ResultCallback[OrderProcessedEndpointSourceHandlerState, *types.OrderProcessed, *types.OrderProcessed, error]
	done     bool
}

func (r *orderResultContext) SetResultCallback(key string, callback kafka.ResultCallback[OrderProcessedEndpointSourceHandlerState, *types.OrderProcessed, *types.OrderProcessed, error]) {
	r.key, r.callback = key, callback
}
func (r *orderResultContext) Done() { r.done = true }

func TestOrderProcessedSourceDecodesBeforeAcknowledgement(t *testing.T) {
	ctx := t.Context()
	stream := mappingStream[*types.OrderProcessed]{}
	handler, err := MakeOrderProcessedEndpointSource(ctx, &cfg.KafkaEndpointConfig{}, stream.GetEnvironment(), nil)
	require.NoError(t, err)
	var values []*types.OrderProcessed
	var failures []error
	sc := runtime.MakeStreamContext[*types.OrderProcessed, *types.OrderProcessed, error](stream, nil,
		runtime.CollectFunc[*types.OrderProcessed](func(actual context.Context, value *types.OrderProcessed) {
			require.Equal(t, ctx, actual)
			values = append(values, value)
		}), runtime.CollectFunc[error](func(actual context.Context, err error) {
			require.Equal(t, ctx, actual)
			failures = append(failures, err)
		}))
	offsets, err := handler.RestoreCheckpoint(ctx, sc)
	require.NoError(t, err)
	require.Nil(t, offsets)
	require.Zero(t, handler.Concurrency(sc))
	want := &types.OrderProcessed{
		OrderID:        "order-1",
		EventID:        "event-1",
		Status:         "CONFIRMED",
		TotalItems:     2,
		ConfirmedItems: 2,
	}
	payload, err := json.Marshal(want)
	require.NoError(t, err)
	work, state, err := handler.BeginRequest(ctx, sc)
	require.NoError(t, err)
	result := &orderResultContext{}
	require.NoError(t, handler.ConsumeMessage(work, sc, state, kafka.ConsumerMessage{
		Value: payload,
	}, result))
	require.Equal(t, []*types.OrderProcessed{want}, values)
	require.Equal(t, want.EventID, result.key)
	require.Equal(t, result.key, handler.GetMessageID(work, sc, state, want))
	require.NotNil(t, result.callback)
	require.False(t, result.done)
	handler.EndRequest(work, sc, nil, state)
	for _, payload := range []string{"invalid", `{"order_id":"order-1"}`} {
		work, state, err = handler.BeginRequest(ctx, sc)
		require.NoError(t, err)
		bad := &orderResultContext{}
		err = handler.ConsumeMessage(work, sc, state, kafka.ConsumerMessage{
			Value: []byte(payload),
		}, bad)
		require.Error(t, err)
		handler.EndRequest(work, sc, err, state)
		require.Nil(t, bad.callback)
		require.False(t, bad.done)
	}
	require.Len(t, values, 1)
	fault := errors.New("broker unavailable")
	handler.OnError(ctx, sc, fault)
	require.Equal(t, []error{fault}, failures)
}
