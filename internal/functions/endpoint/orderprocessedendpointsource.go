package endpoint

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	datasourcekafka "github.com/gorundebug/servicelib/datasource/kafka"
	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"

	"github.com/gorundebug/model_go/pkg/types"
)

// orderProcessedEndpointHandler is a type alias for the EndpointHandler generic instantiation used throughout this file.
type orderProcessedEndpointHandler = datasourcekafka.EndpointHandler[OrderProcessedEndpointSourceHandlerState, *types.OrderProcessed, *types.OrderProcessed, error]

var _ orderProcessedEndpointHandler = (*OrderProcessedEndpointSource)(nil)

func MakeEndpointConsumerOrderProcessedEndpointSource(stream runtime.TypedInputStream[*types.OrderProcessed, *types.OrderProcessed, error], handler orderProcessedEndpointHandler) (runtime.Consumer[*types.OrderProcessed], error) {
	return datasourcekafka.MakeSaramaKafkaEndpointConsumer[OrderProcessedEndpointSourceHandlerState, *types.OrderProcessed, *types.OrderProcessed, error](stream, handler)
}

// OrderProcessedEndpointSourceHandlerState holds per-message state created by BeginRequest for each Kafka message.
// Enables safe concurrent processing — no synchronization needed between messages.
// Add fields here to carry data across BeginRequest → ConsumeMessage → EndRequest.
type OrderProcessedEndpointSourceHandlerState struct {
}

// OrderProcessedEndpointSource has this behaviour:
//
// Exchange at-least-once OrderProcessed events keyed by order ID for partitioning. Include a stable event ID so
// consumers can recognize redelivery of the same result.
// Producers include the final status, processing time, total and confirmed item counts, and a failure reason for
// unsuccessful orders.
// Consumers decode the event and mark its Kafka message processed only after the pipeline handles it successfully.
type OrderProcessedEndpointSource struct{}

// RestoreCheckpoint keeps broker-managed positions; this example has no external durable checkpoint.
func (ep *OrderProcessedEndpointSource) RestoreCheckpoint(_ context.Context, _ datasourcekafka.StreamContext[*types.OrderProcessed, *types.OrderProcessed, error]) (map[int32]int64, error) {
	return nil, nil
}

// OnError reports a transport failure without acknowledging any Kafka record.
func (ep *OrderProcessedEndpointSource) OnError(ctx context.Context, sc datasourcekafka.StreamContext[*types.OrderProcessed, *types.OrderProcessed, error], err error) {
	if err != nil {
		sc.ErrorCollect(ctx, err)
	}
}

// Concurrency returns the maximum number of messages processed concurrently.
// Return 0 for unlimited concurrency (bounded only by partition count).
func (ep *OrderProcessedEndpointSource) Concurrency(_ datasourcekafka.StreamContext[*types.OrderProcessed, *types.OrderProcessed, error]) int {
	return 0
}

// BeginRequest is called once per Kafka message, before ConsumeMessage.
// MUST:
//   - Extract trace/correlation data from msgData.Headers and store in OrderProcessedEndpointSourceHandlerState
//   - Return non-nil error to reject the message — framework will NOT call
//     ConsumeMessage or EndRequest; release any acquired resources here.
func (ep *OrderProcessedEndpointSource) BeginRequest(ctx context.Context, _ datasourcekafka.StreamContext[*types.OrderProcessed, *types.OrderProcessed, error]) (context.Context, OrderProcessedEndpointSourceHandlerState, error) {
	return ctx, OrderProcessedEndpointSourceHandlerState{}, nil
}

// ConsumeMessage is called once per Kafka message.
// Typical pattern (async pipeline result):
//  1. Deserialize msgData.Value ([]byte) → *types.OrderProcessed and emit via sc.Collect
//  2. Register result callback: resultCtx.SetResultCallback(id, func(...) bool {
//     push result downstream; return true
//     })
//  3. Call resultCtx.Done() to signal end of synchronous processing
//
// Explicit offset control:
//   - msgData.MarkMessage() — mark offset for auto-commit (default Sarama behaviour)
//   - msgData.Commit()      — commit offset immediately (manual commit mode)
//
// Thread safety: GetMessageID and result callbacks may run CONCURRENTLY with
// ConsumeMessage — synchronise access to OrderProcessedEndpointSourceHandlerState accordingly.
// Return non-nil error to abort; EndRequest is called with that error.
func (ep *OrderProcessedEndpointSource) ConsumeMessage(ctx context.Context, sc datasourcekafka.StreamContext[*types.OrderProcessed, *types.OrderProcessed, error], _ OrderProcessedEndpointSourceHandlerState, msgData datasourcekafka.ConsumerMessage, resultCtx datasourcekafka.ResultContext[OrderProcessedEndpointSourceHandlerState, *types.OrderProcessed, *types.OrderProcessed, error]) error {
	value := &types.OrderProcessed{}
	if err := json.Unmarshal(msgData.Value, value); err != nil {
		return fmt.Errorf("decode OrderProcessed message: %w", err)
	}
	if value.EventID == "" {
		return errors.New("order processed event ID is required")
	}
	resultCtx.SetResultCallback(value.EventID, func(_ context.Context, _ datasourcekafka.StreamContext[*types.OrderProcessed, *types.OrderProcessed, error], _ OrderProcessedEndpointSourceHandlerState, _ *types.OrderProcessed) bool {
		msgData.MarkMessage("")
		resultCtx.Done()
		return true
	})
	sc.Collect(ctx, value)
	return nil
}

// GetMessageID returns a stable correlation ID from *types.OrderProcessed so the framework can
// route async pipeline results back to the correct ResultContext callback.
// Return "" if this endpoint does not use async result routing.
func (ep *OrderProcessedEndpointSource) GetMessageID(_ context.Context, _ datasourcekafka.StreamContext[*types.OrderProcessed, *types.OrderProcessed, error], _ OrderProcessedEndpointSourceHandlerState, value *types.OrderProcessed) string {
	return value.EventID
}

// EndRequest finalises processing after Done() is signalled (or on ConsumeMessage error).
// err is the first non-nil error from any earlier stage; nil on the happy path.
// Does NOT return an error — log or record metrics here; release resources.
func (ep *OrderProcessedEndpointSource) EndRequest(_ context.Context, _ datasourcekafka.StreamContext[*types.OrderProcessed, *types.OrderProcessed, error], err error, _ OrderProcessedEndpointSourceHandlerState) {
}

// OrderProcessedEndpointSourceDependencies contains application-owned dependencies for this maker.
type OrderProcessedEndpointSourceDependencies struct{}

// MakeOrderProcessedEndpointSource implements the handler for the OrderProcessed Kafka source endpoint.
// It consumes messages from a Kafka topic and produces them into the stream.
// Instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeOrderProcessedEndpointSource(ctx context.Context, cfg *runtimecfg.KafkaEndpointConfig, env environment.ServiceEnvironment, _ *OrderProcessedEndpointSourceDependencies) (*OrderProcessedEndpointSource, error) {
	return &OrderProcessedEndpointSource{}, nil
}
