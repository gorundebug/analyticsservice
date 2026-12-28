package multijoinanalytics

import (
	"context"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/datastruct"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/analyticsservice/internal/types"
)

var _ transformation.KeyByFunction[*types.AnalyticsEvent, string, *types.AnalyticsEvent] = (*KeyPaymentsForMultiJoin)(nil)

// KeyPaymentsForMultiJoin has this behaviour:
//
// Key the payment analytics event for the multi-way join.
type KeyPaymentsForMultiJoin struct{}

func (f *KeyPaymentsForMultiJoin) KeyBy(ctx context.Context, _ runtime.Stream, value *types.AnalyticsEvent, out runtime.Collect[datastruct.KeyValue[string, *types.AnalyticsEvent]]) {
	out.Out(ctx, datastruct.KeyValue[string, *types.AnalyticsEvent]{
		Key:   value.Key,
		Value: value,
	})
}

// KeyPaymentsForMultiJoinDependencies contains application-owned dependencies for this maker.
type KeyPaymentsForMultiJoinDependencies struct{}

// MakeKeyPaymentsForMultiJoin is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeKeyPaymentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForMultiJoinDependencies) (*KeyPaymentsForMultiJoin, error) {
	return &KeyPaymentsForMultiJoin{}, nil
}
