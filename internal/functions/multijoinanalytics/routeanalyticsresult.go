package multijoinanalytics

import (
	"context"
	"fmt"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/analyticsservice/internal/types"
)

var _ transformation.BuildSwitchFunction[*types.AnalyticsResult] = (*RouteAnalyticsResult)(nil)

// RouteAnalyticsResult has this behaviour:
//
// Route analytics results with a total of at least 50 to the first branch and all others to the second branch.
type RouteAnalyticsResult struct{}

func (f *RouteAnalyticsResult) BuildSwitch(_ runtime.Stream, whenItems []transformation.When) (func(*types.AnalyticsResult) int, error) {
	if len(whenItems) != 2 {
		return nil, fmt.Errorf("analytics result case requires exactly 2 branches, got %d", len(whenItems))
	}
	return func(value *types.AnalyticsResult) int {
		if value.Total >= 50 {
			return 0
		}
		return 1
	}, nil
}

// RouteAnalyticsResultDependencies contains application-owned dependencies for this maker.
type RouteAnalyticsResultDependencies struct{}

// MakeRouteAnalyticsResult is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeRouteAnalyticsResult(ctx context.Context, cfg *runtimecfg.CaseStreamConfig, env environment.ServiceEnvironment, _ *RouteAnalyticsResultDependencies) (*RouteAnalyticsResult, error) {
	return &RouteAnalyticsResult{}, nil
}
