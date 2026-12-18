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

var _ transformation.KeyByFunction[*types.AnalyticsEvent, string, *types.AnalyticsEvent] = (*KeyOrdersForMultiJoin)(nil)

// KeyOrdersForMultiJoin
type KeyOrdersForMultiJoin struct{}

func (f *KeyOrdersForMultiJoin) KeyBy(ctx context.Context, _ runtime.Stream, value *types.AnalyticsEvent, out runtime.Collect[datastruct.KeyValue[string, *types.AnalyticsEvent]]) {
	out.Out(ctx, datastruct.KeyValue[string, *types.AnalyticsEvent]{
		Key:   value.Key,
		Value: value,
	})
}

// MakeKeyOrdersForMultiJoin is instantiated once at application startup via its maker function.
// Fields of this struct are not protected by any synchronization — do not use
// shared mutable state here without external synchronization.
type KeyOrdersForMultiJoinDependencies struct{}

func MakeKeyOrdersForMultiJoin(ctx context.Context, cfg *runtimecfg.KeyByStreamConfig, env environment.ServiceEnvironment, _ *KeyOrdersForMultiJoinDependencies) (*KeyOrdersForMultiJoin, error) {
	return &KeyOrdersForMultiJoin{}, nil
}
