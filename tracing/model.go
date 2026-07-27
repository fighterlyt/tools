package tracing

import (
	"github.com/pkg/errors"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

type InitArgument struct {
	Name     string
	Version  string
	Endpoint string
	Insecure bool
}

func NewInitArgument(name, version, endpoint string, insecure bool) *InitArgument {
	return &InitArgument{
		Name:     name,
		Version:  version,
		Endpoint: endpoint,
		Insecure: insecure,
	}
}

func (i InitArgument) validate() error {
	if i.Name == `` {
		return errors.New(`名称不能为空`)
	}

	if i.Version == `` {
		return errors.New(`版本不能为空`)
	}

	return nil
}

func (i InitArgument) newResource() *resource.Resource {
	return newResource(i.Name, i.Version)
}

func newResource(name, version string) *resource.Resource {
	r, _ := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(name),
			semconv.ServiceVersion(version),
		),
	)

	return r
}
