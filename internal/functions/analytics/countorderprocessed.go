package analytics

import (
	"context"
	"fmt"
	"sync"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/runtime/environment/metrics"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/model_go/pkg/types"
)

var _ transformation.ProcessFunction[*types.OrderProcessed, *types.OrderProcessed, error] = (*CountOrderProcessed)(nil)

// CountOrderProcessed has this behaviour:
//
// Count successful and unsuccessful order result events using the event ID to recognize redelivery, then return every
// event unchanged for acknowledgement.
//
// Identities are kept in a local FIFO window of 65536; eviction, restart or partition reassignment may recount older
// events.
type CountOrderProcessed struct {
	ordersTotal metrics.Int64CounterVec
	mu          sync.Mutex
	seen        map[string]struct{}
	recent      []string
	next        int
}

func (f *CountOrderProcessed) Process(ctx context.Context, _ runtime.Stream, value *types.OrderProcessed, out runtime.Collect[*types.OrderProcessed], _ runtime.Collect[error]) {
	f.mu.Lock()
	_, duplicate := f.seen[value.EventID]
	if !duplicate {
		const capacity = 65536
		if len(f.recent) == capacity {
			delete(f.seen, f.recent[f.next])
			f.recent[f.next] = value.EventID
			f.next = (f.next + 1) % capacity
		} else {
			f.recent = append(f.recent, value.EventID)
		}
		f.seen[value.EventID] = struct{}{}
	}
	f.mu.Unlock()
	if duplicate {
		out.Out(ctx, value)
		return
	}
	result := "unsuccessful"
	if value.Status == "CONFIRMED" {
		result = "successful"
	}
	f.ordersTotal.With(metrics.Labels{"result": result}).Inc(ctx)
	out.Out(ctx, value)
}

// CountOrderProcessedDependencies contains application-owned dependencies for this maker.
type CountOrderProcessedDependencies struct{}

// MakeCountOrderProcessed is instantiated once at application startup via its maker function.
// The recent event window is node-owned and protected by its mutex.
func MakeCountOrderProcessed(ctx context.Context, cfg *runtimecfg.ProcessStreamConfig, env environment.ServiceEnvironment, _ *CountOrderProcessedDependencies) (*CountOrderProcessed, error) {
	counter, err := env.Metrics().Scope("analytics", nil).CounterVec(
		"orders_total", "Distinct order result events observed by result (recent ID window)",
	)
	if err != nil {
		return nil, fmt.Errorf("create counter orders_total: %w", err)
	}
	return &CountOrderProcessed{
		ordersTotal: counter,
		seen:        make(map[string]struct{}),
	}, nil
}
