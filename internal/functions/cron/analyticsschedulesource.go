package cron

import (
	"context"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/datasource"
	datasourceendpoint "github.com/gorundebug/servicelib/datasource/cron"
	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
)

var _ runtime.ScheduleEndpointFunction[AnalyticsScheduleSourceHandlerState, string, any, error] = (*AnalyticsScheduleSource)(nil)

func MakeEndpointConsumerAnalyticsScheduleSource[T, R, E any](
	stream runtime.TypedInputStream[T, R, E],
	function runtime.ScheduleEndpointFunction[AnalyticsScheduleSourceHandlerState, T, R, E],
) (runtime.Consumer[T], error) {
	return datasource.GocronEndpointConsumer(stream, function)
}

// AnalyticsScheduleSource has this behaviour:
//
// Create an analytics job message for the local scheduled firing: the word analytics, the schedule ID and the trigger
// ID, joined by colons.
type AnalyticsScheduleSource struct{}

// AnalyticsScheduleSourceHandlerState owns resources for one schedule invocation, never shared mutable state.
type AnalyticsScheduleSourceHandlerState struct{}

// BeginRequest can read settings through the supplied stream configuration.
// Acquire per-invocation resources here and release them in EndRequest.
// A rejected BeginRequest must release resources acquired before its error.
func (f *AnalyticsScheduleSource) BeginRequest(
	ctx context.Context,
	sc datasourceendpoint.StreamContext[string, any, error],
) (context.Context, AnalyticsScheduleSourceHandlerState, error) {
	_ = sc
	return ctx, AnalyticsScheduleSourceHandlerState{}, nil
}

// Create an analytics job message identifying the local scheduled firing.
func (f *AnalyticsScheduleSource) ConsumeMessage(
	ctx context.Context,
	sc datasourceendpoint.StreamContext[string, any, error],
	state AnalyticsScheduleSourceHandlerState,
	trigger runtime.ScheduleTrigger,
) error {
	sc.Collect(ctx, "analytics:"+trigger.ScheduleID+":"+trigger.TriggerID)
	return nil
}

// EndRequest follows the correlated result/error/cancellation when a result
// is bound. Without a result it completes submission, NOT downstream work.
func (f *AnalyticsScheduleSource) EndRequest(
	_ context.Context,
	_ datasourceendpoint.StreamContext[string, any, error],
	_ error,
	_ AnalyticsScheduleSourceHandlerState,
) {
}

// AnalyticsScheduleSourceDependencies contains additional application-owned capabilities.
type AnalyticsScheduleSourceDependencies struct{}

// MakeAnalyticsScheduleSource constructs the endpoint function once during service startup.
func MakeAnalyticsScheduleSource(
	_ context.Context, _ *runtimecfg.CronEndpointConfig,
	_ environment.ServiceEnvironment,
	_ *AnalyticsScheduleSourceDependencies,
) (*AnalyticsScheduleSource, error) {
	return &AnalyticsScheduleSource{}, nil
}
