// Package plugintelemetry carries trace context across the boundary between the deploy
// engine and a plugin.
//
// Only the context crosses, never the decision to trace. The propagator is whichever one
// the host process installed, so a process that installed none injects nothing and a
// build that traces nothing carries no tracing machinery beyond OpenTelemetry's
// propagator interface.
package plugintelemetry

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// UnaryClientInterceptor puts the caller's trace context into the metadata of every
// unary call, so that the work the far side does belongs to the trace that asked for it.
//
// Every plugin RPC is unary, so this covers the whole of the boundary.
//
// Deliberately not behind a flag of its own, unlike spanning the calls themselves.
// Propagation is a few metadata entries with no span and no exporter traffic, and it is
// what a plugin author's own spans hang from: without it their spans become roots with
// nothing to tie them to the deployment that caused them.
func UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req any,
		reply any,
		conn *grpc.ClientConn,
		invoke grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		return invoke(withTraceContext(ctx), method, req, reply, conn, opts...)
	}
}

// Joined onto the outgoing metadata rather than replacing it, and only where something
// was injected, so that a process with no propagator installed pays one empty map rather
// than a copy of the metadata on every call.
func withTraceContext(ctx context.Context) context.Context {
	injected := metadata.MD{}
	otel.GetTextMapPropagator().Inject(ctx, metadataCarrier(injected))
	if len(injected) == 0 {
		return ctx
	}

	existing, _ := metadata.FromOutgoingContext(ctx)

	return metadata.NewOutgoingContext(ctx, metadata.Join(existing, injected))
}

// Adapts gRPC metadata to what a propagator writes into.
//
// gRPC lowercases metadata keys and the propagator's own keys are already lower case, so
// nothing here has to reconcile the two.
type metadataCarrier metadata.MD

func (c metadataCarrier) Get(key string) string {
	values := metadata.MD(c).Get(key)
	if len(values) == 0 {
		return ""
	}

	return values[0]
}

func (c metadataCarrier) Set(key string, value string) {
	metadata.MD(c).Set(key, value)
}

func (c metadataCarrier) Keys() []string {
	keys := make([]string, 0, len(c))
	for key := range c {
		keys = append(keys, key)
	}

	return keys
}

var _ propagation.TextMapCarrier = metadataCarrier{}
