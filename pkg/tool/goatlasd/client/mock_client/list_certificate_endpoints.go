package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
)

func (c *Client) ListCertificateEndpoints(
	context.Context,
) ([]client.CertificateEndpoint, error) {
	return c.CertificateEndpointList, c.Failure
}
