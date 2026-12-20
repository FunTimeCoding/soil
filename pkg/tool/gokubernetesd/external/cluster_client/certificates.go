package cluster_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/domain/quantity_text"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/domain/unstructured_object"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/response"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"sort"
	"strings"
)

func (c *Client) Certificates(
	x context.Context,
) ([]response.CertificateSummary, error) {
	certs, f := c.Dynamic().Resource(constant.CertificateGVR).Namespace("").List(
		x,
		v1.ListOptions{},
	)

	if f != nil {
		if strings.Contains(
			f.Error(),
			"could not find the requested resource",
		) {
			return nil, not_configured.Format(
				"cert-manager not installed - Certificate CRD not found",
			)
		}

		return nil, refusal.Classify(f)
	}

	requests, g := c.Dynamic().Resource(constant.CertificateRequestGVR).Namespace(
		"",
	).List(x, v1.ListOptions{})
	var requestStatus map[string]string

	if g == nil {
		requestStatus = unstructured_object.BuildRequestStatus(requests)
	}

	result := []response.CertificateSummary{}

	for _, cert := range certs.Items {
		dnsNames := unstructured_object.ExtractDnsNames(cert.Object)
		expiryTime := unstructured_object.ExtractNestedString(
			cert.Object,
			"status",
			"notAfter",
		)
		ready := unstructured_object.ExtractConditionStatus(cert.Object)
		summary := response.CertificateSummary{
			Name:       cert.GetName(),
			Namespace:  cert.GetNamespace(),
			DnsNames:   join.CommaSpace(dnsNames),
			Ready:      ready,
			ExpireTime: expiryTime,
			Expires:    quantity_text.Expiry(expiryTime),
		}
		key := fmt.Sprintf("%s/%s", cert.GetNamespace(), cert.GetName())

		if status, okay := requestStatus[key]; okay {
			summary.Renewal = status
		}

		result = append(result, summary)
	}

	sort.Slice(
		result,
		func(i, j int) bool {
			return result[i].ExpireTime < result[j].ExpireTime
		},
	)

	return result, nil
}
