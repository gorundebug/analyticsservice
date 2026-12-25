package endpoint

import (
	"context"
	"fmt"
	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	localsink "github.com/gorundebug/servicelib/datasink/localsink"
	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"

	"github.com/gorundebug/analyticsservice/internal/types"
)

// standardAnalyticsSinkHandler is a type alias for the EndpointHandler generic instantiation used throughout this file.
type standardAnalyticsSinkHandler = localsink.EndpointHandler[StandardAnalyticsSinkHandlerState, *types.AnalyticsResult, error]

var _ standardAnalyticsSinkHandler = (*StandardAnalyticsSink)(nil)

func MakeEndpointConsumerStandardAnalyticsSink(stream runtime.TypedSinkStream[*types.AnalyticsResult, error], handler standardAnalyticsSinkHandler) (runtime.Consumer[*types.AnalyticsResult], error) {
	return localsink.MakeCustomEndpointConsumer[StandardAnalyticsSinkHandlerState, *types.AnalyticsResult, error](stream, handler)
}

// StandardAnalyticsSinkHandlerState holds state for one invocation after successful BeginRequest.
// Enables safe concurrent processing — no synchronization needed between streams.
// Add fields here to carry data across BeginRequest → ConsumeMessage → EndRequest.
type StandardAnalyticsSinkHandlerState struct {
}

// StandardAnalyticsSink
type StandardAnalyticsSink struct{}

// GetStreamID identifies the logical stream; each input value has its own request lifecycle.
// The ID is carried in the context; handler state is not shared between input values.
func (ep *StandardAnalyticsSink) GetStreamID(_ context.Context, _ *types.AnalyticsResult) string {
	//TODO: return grouping key from *types.AnalyticsResult (e.g. tenant/session ID), or ""
	return ""
}

// BeginRequest initializes one invocation. A rejection skips ConsumeMessage and EndRequest.
// Release any partially created resources before returning an error.
// // Validate and record analytics results routed to the standard Case branch.
func (ep *StandardAnalyticsSink) BeginRequest(ctx context.Context, _ runtime.Stream) (context.Context, StandardAnalyticsSinkHandlerState, error) {
	//TODO: initialise StandardAnalyticsSinkHandlerState, set up any per-request resources
	return ctx, StandardAnalyticsSinkHandlerState{}, nil
}

// ConsumeMessage processes one value *types.AnalyticsResult from the stream.
// MUST:
//   - Perform the sink operation (write to DB, call API, etc.)
//   - Map result to error and push downstream via resultStream.Out(ctx, r)
//   - Leave resultStream unused if this is a terminal sink with no downstream consumers
//
// Return non-nil error to abort; EndRequest is called with that error.
func (ep *StandardAnalyticsSink) ConsumeMessage(_ context.Context, _ runtime.Stream, _ StandardAnalyticsSinkHandlerState, value *types.AnalyticsResult, resultStream runtime.Collect[error]) error {
	if value.Key != "standard" || value.Total != 6 || value.Kind != "multi" {
		return fmt.Errorf("standard analytics: unexpected result key=%q total=%d kind=%q", value.Key, value.Total, value.Kind)
	}
	return nil
}

// EndRequest finalises this invocation after ConsumeMessage (including failure).
// err is the first non-nil error from ConsumeMessage; nil on the happy path.
// Does NOT return an error — flush/commit here; release resources.
func (ep *StandardAnalyticsSink) EndRequest(_ context.Context, _ runtime.Stream, err error, _ StandardAnalyticsSinkHandlerState) {
	//TODO: flush/commit buffered state, release resources; err != nil means ConsumeMessage failed
}

// StandardAnalyticsSinkDependencies contains application-owned dependencies for this maker.
type StandardAnalyticsSinkDependencies struct{}

// MakeStandardAnalyticsSink implements the handler for the StandardAnalyticsSink local sink endpoint.
// It receives messages from the stream and writes them to a local destination.
// Instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeStandardAnalyticsSink(ctx context.Context, cfg *runtimecfg.CustomEndpointConfig, env environment.ServiceEnvironment, _ *StandardAnalyticsSinkDependencies) (*StandardAnalyticsSink, error) {
	return &StandardAnalyticsSink{}, nil
}
