package cluster_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/domain/unstructured_object"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/certificate_detail"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Client) Certificate(
	x context.Context,
	name string,
	namespace string,
	unfiltered bool,
) (*certificate_detail.Detail, error) {
	cert, f := c.Dynamic().Resource(constant.CertificateGVR).Namespace(
		namespace,
	).Get(x, name, v1.GetOptions{})

	if f != nil {
		return nil, refusal.Classify(f)
	}

	requests, g := c.Dynamic().Resource(constant.CertificateRequestGVR).Namespace(
		namespace,
	).List(x, v1.ListOptions{})
	var latestRequest map[string]any

	if g == nil {
		for _, q := range requests.Items {
			if unstructured_object.ExtractOwnerCertificate(q.Object) == name {
				latestRequest = q.Object
			}
		}
	}

	filtered := unstructured_object.FilterObject(cert.Object, unfiltered)
	var requestObject map[string]any
	allFiltered := filtered.Filtered

	if latestRequest != nil {
		requestFiltered := unstructured_object.FilterObject(
			latestRequest,
			unfiltered,
		)
		requestObject = requestFiltered.Object

		if len(requestFiltered.Filtered) > 0 {
			allFiltered = append(allFiltered, requestFiltered.Filtered...)
		}
	}

	return certificate_detail.New(
		filtered.Object,
		requestObject,
		allFiltered,
	), nil
}
