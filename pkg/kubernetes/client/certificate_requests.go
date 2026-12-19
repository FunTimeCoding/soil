package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/certificate_request"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func (c *Client) CertificateRequests(x context.Context) (
	[]certificate_request.CertificateRequest,
	error,
) {
	list, e := c.dynamic.Resource(constant.CertificateRequestGVR).List(
		x,
		v1.ListOptions{},
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	var result []certificate_request.CertificateRequest

	for _, item := range list.Items {
		request := certificate_request.CertificateRequest{
			Name:      item.GetName(),
			Namespace: item.GetNamespace(),
			Ready:     true,
			Created:   item.GetCreationTimestamp().Time,
		}
		conditions, _, f := unstructured.NestedSlice(
			item.Object,
			constant.StatusField,
			constant.ConditionsField,
		)

		if f != nil {
			return nil, f
		}

		for _, raw := range conditions {
			o, isMap := raw.(map[string]any)

			if !isMap {
				continue
			}

			if o[constant.ConditionFieldType] != constant.ConditionReady {
				continue
			}

			if o[constant.ConditionFieldStatus] != constant.ConditionStatusTrue {
				request.Ready = false

				if m, isString := o[constant.ConditionFieldMessage].(string); isString {
					request.Message = m
				}
			}
		}

		result = append(result, request)
	}

	return result, nil
}
