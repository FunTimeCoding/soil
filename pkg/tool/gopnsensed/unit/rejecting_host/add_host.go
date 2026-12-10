package rejecting_host

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/opnsense/request"
)

func (c *Client) AddHost(context.Context, *request.Host) (string, error) {
	return "", validation.New("host rejected: ip: invalid address")
}
