package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/certificate_endpoint"
)

type EndpointCollector interface {
	Source() string
	Collect(x context.Context) ([]*certificate_endpoint.Endpoint, error)
}
