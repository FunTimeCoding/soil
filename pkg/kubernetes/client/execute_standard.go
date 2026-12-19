package client

import (
	"context"
	"os"
)

func (c *Client) ExecuteStandard(
	x context.Context,
	namespace string,
	pod string,
	container string,
	command ...string,
) error {
	return c.Execute(
		x,
		os.Stdout,
		os.Stderr,
		namespace,
		pod,
		container,
		command...,
	)
}
