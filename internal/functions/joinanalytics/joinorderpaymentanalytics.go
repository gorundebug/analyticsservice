package joinanalytics

import (
	"context"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/runtime/environment/log"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/analyticsservice/internal/types"
)

var _ transformation.JoinFunction[string, *types.AnalyticsEvent, *types.AnalyticsEvent, *types.AnalyticsResult] = (*JoinOrderPaymentAnalytics)(nil)

// JoinOrderPaymentAnalytics has this behaviour:
//
// Join matching order and payment analytics events and emit their combined total.
type JoinOrderPaymentAnalytics struct {
	logger log.Logger
}

func (f *JoinOrderPaymentAnalytics) Join(ctx context.Context, _ runtime.Stream, key string, leftValue []*types.AnalyticsEvent, rightValue []*types.AnalyticsEvent, out runtime.Collect[*types.AnalyticsResult], err error) bool {
	if err != nil {
		f.logger.Error(ctx, "join of order and payment failed", log.Err(err))
		return false
	}
	if len(leftValue) == 0 || len(rightValue) == 0 {
		return false
	}
	out.Out(ctx, &types.AnalyticsResult{
		Key:   key,
		Total: leftValue[0].Value + rightValue[0].Value,
		Kind:  "join",
	})
	return true
}

// JoinOrderPaymentAnalyticsDependencies contains application-owned dependencies for this maker.
type JoinOrderPaymentAnalyticsDependencies struct{}

// MakeJoinOrderPaymentAnalytics is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeJoinOrderPaymentAnalytics(ctx context.Context, cfg *runtimecfg.JoinStreamConfig, env environment.ServiceEnvironment, _ *JoinOrderPaymentAnalyticsDependencies) (*JoinOrderPaymentAnalytics, error) {
	return &JoinOrderPaymentAnalytics{
		logger: env.Log(),
	}, nil
}
