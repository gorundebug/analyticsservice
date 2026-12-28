package cron

import (
	"context"
	"testing"

	"github.com/gorundebug/servicelib/runtime"
	cfg "github.com/gorundebug/servicelib/runtime/config"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/runtime/environment/log"
	"github.com/stretchr/testify/require"
)

type scheduleEnvironment struct{ environment.ServiceEnvironment }

func (scheduleEnvironment) Log() log.Logger { return log.NoopLogger{} }

type scheduleStream struct {
	runtime.TypedSerializedStream[string]
}

func (scheduleStream) GetEnvironment() environment.ServiceEnvironment { return scheduleEnvironment{} }

func TestAnalyticsScheduleSourceLifecycle(t *testing.T) {
	ctx := t.Context()
	stream := scheduleStream{}
	handler, err := MakeAnalyticsScheduleSource(ctx, &cfg.CronEndpointConfig{}, stream.GetEnvironment(), nil)
	require.NoError(t, err)
	var values []string
	sc := runtime.MakeStreamContext[string, any, error](stream, nil, runtime.CollectFunc[string](func(actual context.Context, value string) {
		require.Equal(t, ctx, actual)
		values = append(values, value)
	}), runtime.CollectFunc[error](func(context.Context, error) { t.Fatal("unexpected error") }))
	work, state, err := handler.BeginRequest(ctx, sc)
	require.NoError(t, err)
	require.NoError(t, handler.ConsumeMessage(work, sc, state, runtime.ScheduleTrigger{
		ScheduleID: "analytics",
		TriggerID:  "tick-1",
	}))
	handler.EndRequest(work, sc, nil, state)
	require.Equal(t, []string{"analytics:analytics:tick-1"}, values)
}
