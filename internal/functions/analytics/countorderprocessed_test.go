package analytics

import (
	"context"
	"testing"

	"github.com/gorundebug/model_go/pkg/types"
	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment/metrics"
	"github.com/stretchr/testify/require"
)

type resultCounterVec map[string]*resultCounter
type resultCounter struct{ count int64 }

func (v resultCounterVec) With(labels metrics.Labels) metrics.Int64Counter {
	return v[labels["result"]]
}
func (c *resultCounter) Inc(ctx context.Context)            { c.Add(ctx, 1) }
func (c *resultCounter) Add(_ context.Context, value int64) { c.count += value }

func TestCountOrderProcessed_Process(t *testing.T) {
	successful := &resultCounter{}
	unsuccessful := &resultCounter{}
	f := &CountOrderProcessed{
		ordersTotal: resultCounterVec{"successful": successful, "unsuccessful": unsuccessful},
		seen:        make(map[string]struct{}),
	}
	ctx := context.Background()
	var collected []*types.OrderProcessed
	out := runtime.CollectFunc[*types.OrderProcessed](func(actualCtx context.Context, value *types.OrderProcessed) {
		require.Equal(t, ctx, actualCtx)
		collected = append(collected, value)
	})
	reject := runtime.CollectFunc[error](func(_ context.Context, err error) { t.Fatalf("unexpected error: %v", err) })
	values := []*types.OrderProcessed{{OrderID: "a", EventID: "a-item-1", Status: "CONFIRMED"}, {OrderID: "a", EventID: "a-item-2", Status: "FAILED"}, {OrderID: "b", EventID: "b-item-1", Status: "CONFIRMED"}}
	values = append(values, values[0])
	for _, value := range values {
		f.Process(ctx, nil, value, out, reject)
	}
	require.Equal(t, values, collected)
	require.EqualValues(t, 2, successful.count)
	require.EqualValues(t, 1, unsuccessful.count)
}
