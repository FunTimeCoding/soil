package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Client) DeleteCertificateRequest(
	x context.Context,
	namespace string,
	name string,
) error {
	return refusal.Classify(
		c.dynamic.Resource(constant.CertificateRequestGVR).Namespace(namespace).Delete(
			x,
			name,
			v1.DeleteOptions{},
		),
	)
}
