package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/certificate"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func (c *Client) Certificates(x context.Context) ([]certificate.Certificate, error) {
	list, e := c.dynamic.Resource(constant.CertificateGVR).List(
		x,
		v1.ListOptions{},
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	var result []certificate.Certificate

	for _, item := range list.Items {
		issuer, _, f := unstructured.NestedString(
			item.Object,
			constant.SpecField,
			constant.IssuerReferenceField,
			constant.IssuerReferenceName,
		)

		if f != nil {
			return nil, f
		}

		secret, _, h := unstructured.NestedString(
			item.Object,
			constant.SpecField,
			constant.CertificateSecretField,
		)

		if h != nil {
			return nil, h
		}

		hosts, _, i := unstructured.NestedStringSlice(
			item.Object,
			constant.SpecField,
			constant.CertificateHostsField,
		)

		if i != nil {
			return nil, i
		}

		r := certificate.Certificate{
			Name:      item.GetName(),
			Namespace: item.GetNamespace(),
			Issuer:    issuer,
			Secret:    secret,
			Hosts:     hosts,
		}
		conditions, _, g := unstructured.NestedSlice(
			item.Object,
			constant.StatusField,
			constant.ConditionsField,
		)

		if g != nil {
			return nil, g
		}

		for _, raw := range conditions {
			o, isMap := raw.(map[string]any)

			if !isMap {
				continue
			}

			if o[constant.ConditionFieldType] == constant.ConditionReady &&
				o[constant.ConditionFieldStatus] == constant.ConditionStatusTrue {
				r.Ready = true
			}

			if o[constant.ConditionFieldType] == constant.ConditionIssuing {
				r.Issuing = true
			}
		}

		result = append(result, r)
	}

	return result, nil
}
