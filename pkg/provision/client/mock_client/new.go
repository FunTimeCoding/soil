package mock_client

import (
	"github.com/funtimecoding/soil/pkg/failure"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func New(address string) *Client {
	result := &Client{
		address:           address,
		hostCommandStatus: constant.StoreStatusSuccess,
	}
	result.failures = failure.New(result.PostTrigger)

	return result
}
