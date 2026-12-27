package multijoinanalytics

import (
	"testing"

	"github.com/gorundebug/servicelib/transformation"
	"github.com/stretchr/testify/require"

	"github.com/gorundebug/analyticsservice/internal/types"
)

func TestRouteAnalyticsResult_BuildSwitch(t *testing.T) {
	f := &RouteAnalyticsResult{}
	_, err := f.BuildSwitch(nil, nil)
	require.Error(t, err)
	selectBranch, err := f.BuildSwitch(nil, make([]transformation.When, 2))
	require.NoError(t, err)
	require.Equal(t, 0, selectBranch(&types.AnalyticsResult{Total: 50}))
	require.Equal(t, 1, selectBranch(&types.AnalyticsResult{Total: 49}))
}
