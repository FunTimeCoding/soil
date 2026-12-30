package mock_client

import (
	"github.com/funtimecoding/soil/pkg/openbao/mock_client/certificate_engine"
	"github.com/funtimecoding/soil/pkg/openbao/status"
)

type Client struct {
	Failure   error
	Closed    int
	status    *status.Status
	health    error
	secrets   map[string]map[string]string
	failWrite error
	engines   map[string]*certificate_engine.Engine
}
