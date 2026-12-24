package plugintelemetry_test

import (
	"context"
	"testing"

	"github.com/newstack-cloud/bluelink/libs/plugin-framework/plugintelemetry"
	"github.com/stretchr/testify/suite"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/baggage"
	"go.opentelemetry.io/otel/propagation"
	oteltrace "go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	testTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	testSpanID  = "00f067aa0ba902b7"
)

// A plugin's own spans hang from whatever the engine put in the call's metadata, so what
// matters is that the identity of the caller's span reaches the far side and that a
// process which is not tracing sends nothing.
type PropagationSuite struct {
	suite.Suite
}

func (s *PropagationSuite) Test_sends_the_callers_trace_to_the_plugin() {
	s.installPropagator()

	sent := s.callWith(s.contextWithSpan(context.Background()))

	s.Require().Len(sent.Get("traceparent"), 1, "sent %v", sent)
	s.Assert().Equal(
		"00-"+testTraceID+"-"+testSpanID+"-01",
		sent.Get("traceparent")[0],
	)
}

// Baggage is what carries the engine's correlation identifiers to a plugin's logger, so
// it has to travel on the same hop as the trace.
func (s *PropagationSuite) Test_sends_baggage_alongside_the_trace() {
	s.installPropagator()

	member, err := baggage.NewMember("requestId", "request-1")
	s.Require().NoError(err)
	carried, err := baggage.New(member)
	s.Require().NoError(err)

	ctx := baggage.ContextWithBaggage(s.contextWithSpan(context.Background()), carried)
	sent := s.callWith(ctx)

	s.Require().Len(sent.Get("baggage"), 1, "sent %v", sent)
	s.Assert().Contains(sent.Get("baggage")[0], "requestId=request-1")
}

// A host that never installed a propagator is not tracing, and the call should look
// exactly as it did before this interceptor existed.
func (s *PropagationSuite) Test_sends_nothing_where_the_host_is_not_tracing() {
	s.installNoPropagator()

	sent := s.callWith(s.contextWithSpan(context.Background()))

	s.Assert().Empty(sent, "a host that is not tracing should add no metadata")
}

// The engine already puts metadata on some calls, and the trace is joined onto it rather
// than written over it.
func (s *PropagationSuite) Test_keeps_metadata_the_caller_already_set() {
	s.installPropagator()

	ctx := metadata.AppendToOutgoingContext(
		s.contextWithSpan(context.Background()),
		"existing-key",
		"existing-value",
	)
	sent := s.callWith(ctx)

	s.Assert().Equal([]string{"existing-value"}, sent.Get("existing-key"))
	s.Assert().Len(sent.Get("traceparent"), 1, "the trace should travel as well")
}

// Stands in for the span the engine would be inside when it calls a plugin. Built from
// identifiers rather than started, so the test needs no tracer provider.
func (s *PropagationSuite) contextWithSpan(ctx context.Context) context.Context {
	traceID, err := oteltrace.TraceIDFromHex(testTraceID)
	s.Require().NoError(err)
	spanID, err := oteltrace.SpanIDFromHex(testSpanID)
	s.Require().NoError(err)

	return oteltrace.ContextWithSpanContext(ctx, oteltrace.NewSpanContext(
		oteltrace.SpanContextConfig{
			TraceID:    traceID,
			SpanID:     spanID,
			TraceFlags: oteltrace.FlagsSampled,
		},
	))
}

func (s *PropagationSuite) installPropagator() {
	s.setPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))
}

func (s *PropagationSuite) installNoPropagator() {
	s.setPropagator(propagation.NewCompositeTextMapPropagator())
}

func (s *PropagationSuite) setPropagator(propagator propagation.TextMapPropagator) {
	previous := otel.GetTextMapPropagator()
	s.T().Cleanup(func() { otel.SetTextMapPropagator(previous) })
	otel.SetTextMapPropagator(propagator)
}

// The metadata the interceptor handed to the call, which is what the far side receives.
func (s *PropagationSuite) callWith(ctx context.Context) metadata.MD {
	var sent metadata.MD
	invoke := func(
		ctx context.Context,
		_ string,
		_ any,
		_ any,
		_ *grpc.ClientConn,
		_ ...grpc.CallOption,
	) error {
		sent, _ = metadata.FromOutgoingContext(ctx)
		return nil
	}

	err := plugintelemetry.UnaryClientInterceptor()(
		ctx,
		"/bluelink.v1.Provider/GetSpecDefinition",
		nil,
		nil,
		nil,
		invoke,
	)
	s.Require().NoError(err)

	return sent
}

func TestPropagationSuite(t *testing.T) {
	suite.Run(t, new(PropagationSuite))
}
