package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/executor"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"io"
	"k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
)

func (c *Client) Execute(
	x context.Context,
	stdout io.Writer,
	stderr io.Writer,
	namespace string,
	pod string,
	container string,
	command ...string,
) error {
	r := c.client.CoreV1().RESTClient().Post().Resource(constant.PodsResource).Namespace(
		namespace,
	).Name(
		pod,
	).SubResource(
		constant.ExecuteSubResource,
	)
	r.VersionedParams(
		&v1.PodExecOptions{
			Command:   command,
			Container: container,
			Stdout:    true,
			Stderr:    true,
		},
		scheme.ParameterCodec,
	)

	return refusal.Classify(
		executor.New(c.configuration, r).StreamWithContext(
			x,
			remotecommand.StreamOptions{Stdout: stdout, Stderr: stderr},
		),
	)
}
