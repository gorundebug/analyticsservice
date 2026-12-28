package multijoinanalytics

import (
	"context"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/runtime/environment/log"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/analyticsservice/internal/types"
)

var _ transformation.MultiJoinFunction[string, any, *types.AnalyticsResult] = (*MultiJoinAnalyticsEvents)(nil)

// MultiJoinAnalyticsEvents has this behaviour:
//
// Combine matching order, payment, and shipment analytics events.
type MultiJoinAnalyticsEvents struct {
	logger log.Logger
}

func (f *MultiJoinAnalyticsEvents) MultiJoin(ctx context.Context, _ runtime.Stream, key string, values [][]interface{}, out runtime.Collect[*types.AnalyticsResult], err error) bool {
	if err != nil {
		f.logger.Error(ctx, "join of analytics events failed", log.Err(err))
		return false
	}
	if len(values) != 3 || len(values[0]) == 0 || len(values[1]) == 0 || len(values[2]) == 0 {
		return false
	}
	order, orderOK := values[0][0].(*types.AnalyticsEvent)
	payment, paymentOK := values[1][0].(*types.AnalyticsEvent)
	shipment, shipmentOK := values[2][0].(*types.AnalyticsEvent)
	if !orderOK || !paymentOK || !shipmentOK {
		return false
	}
	out.Out(ctx, &types.AnalyticsResult{
		Key:   key,
		Total: order.Value + payment.Value + shipment.Value,
		Kind:  "multi",
	})
	return true
}

// MultiJoinAnalyticsEventsDependencies contains application-owned dependencies for this maker.
type MultiJoinAnalyticsEventsDependencies struct{}

// MakeMultiJoinAnalyticsEvents is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeMultiJoinAnalyticsEvents(ctx context.Context, cfg *runtimecfg.MultiJoinStreamConfig, env environment.ServiceEnvironment, _ *MultiJoinAnalyticsEventsDependencies) (*MultiJoinAnalyticsEvents, error) {
	return &MultiJoinAnalyticsEvents{
		logger: env.Log(),
	}, nil
}
