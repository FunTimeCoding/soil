package mock_client

import (
	"github.com/funtimecoding/soil/pkg/openbao/mock_client/certificate_engine"
	"github.com/funtimecoding/soil/pkg/openbao/status"
)

func New() *Client {
	result := &Client{
		status:  status.New(true, false, "2.7.1"),
		secrets: map[string]map[string]string{},
		engines: map[string]*certificate_engine.Engine{},
	}

	return result
}
