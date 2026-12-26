package endpoint_observer

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/served_endpoint"
)

type reading struct {
	endpoint *served_endpoint.Endpoint
	check    *certificate_check.Check
}
