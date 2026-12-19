package client

import (
	"context"
	"strings"
)

func (c *Client) ExecuteSimple(
	x context.Context,
	namespace string,
	pod string,
	command ...string,
) (string, string, error) {
	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	e := c.Execute(x, stdout, stderr, namespace, pod, "", command...)

	return stdout.String(), stderr.String(), e
}
