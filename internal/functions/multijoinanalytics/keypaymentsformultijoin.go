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

// KeyPaymentsForMultiJoin
type KeyPaymentsForMultiJoin struct{}

func (f *KeyPaymentsForMultiJoin) KeyBy(ctx context.Context, _ runtime.Stream, value *types.AnalyticsEvent, out runtime.Collect[datastruct.KeyValue[string, *types.AnalyticsEvent]]) {
	out.Out(ctx, datastruct.KeyValue[string, *types.AnalyticsEvent]{
		Key:   value.Key,
		Value: value,
	})
}

// MakeKeyPaymentsForMultiJoin is instantiated once at application startup via its maker function.
// Fields of this struct are not protected by any synchronization — do not use
// shared mutable state here without external synchronization.
type KeyPaymentsForMultiJoinDependencies struct{}

func MakeKeyPaymentsForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyPaymentsForMultiJoinDependencies) (*KeyPaymentsForMultiJoin, error) {
	return &KeyPaymentsForMultiJoin{}, nil
}
