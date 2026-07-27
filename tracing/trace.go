package tracing

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdkTrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/pkg/errors"
)

var (
	tracer trace.Tracer
)

func Init(argument *InitArgument) error {
	var (
		err      error
		exporter *otlptrace.Exporter
		options  []otlptracehttp.Option
	)

	if argument == nil {
		return errors.New(`参数不能为空`)
	}

	if argument.Endpoint != `` {
		options = append(options, otlptracehttp.WithEndpoint(argument.Endpoint))
	}

	if argument.Insecure {
		options = append(options, otlptracehttp.WithInsecure())
	}

	if exporter, err = otlptracehttp.New(context.Background(), options...); err != nil {
		return errors.Wrap(err, `创建exporter`)
	}

	if err = argument.validate(); err != nil {
		return errors.Wrap(err, `参数校验失败`)
	}

	tp := sdkTrace.NewTracerProvider(sdkTrace.WithBatcher(exporter), sdkTrace.WithResource(argument.newResource()))

	otel.SetTracerProvider(tp)

	tracer = otel.Tracer(argument.Name)

	return nil
}

type Span interface {
	End(error, map[string]attribute.Value)
}

type span struct {
	trace.Span
}

func newSpan(original trace.Span) *span {
	return &span{Span: original}
}

func (s span) End(err error, info map[string]attribute.Value) {
	var (
		msg string
	)

	if err != nil {
		msg = err.Error()
	}

	s.Span.SetAttributes(attribute.KeyValue{Key: `msg`, Value: attribute.StringValue(msg)})

	for k, v := range info {
		s.Span.SetAttributes(attribute.KeyValue{Key: attribute.Key(k), Value: v})
	}

	s.Span.End()
}

func Start(ctx context.Context, name string) (context.Context, Span) {
	resultCTX, resultSpan := tracer.Start(ctx, name) //nolint:spancheck //本意就是被End调用的

	return putTxIDInContext(resultCTX), newSpan(resultSpan)
}

var (
	txID txIDContextKeyType = `txID`
)

type txIDContextKeyType string

func putTxIDInContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, txID, primitive.NewObjectID().Hex())
}

func GetTxIDFromContext(ctx context.Context) string {
	data := ctx.Value(txID)

	if data == nil {
		return ``
	}

	if _, ok := data.(string); ok {
		return data.(string)
	}

	return ``
}
