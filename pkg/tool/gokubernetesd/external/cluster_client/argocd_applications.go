package cluster_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/domain/unstructured_object"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/response"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"sort"
	"strings"
)

func (c *Client) ArgocdApplications(
	x context.Context,
) ([]response.ArgocdSummary, error) {
	apps, f := c.Dynamic().Resource(constant.ArgocdApplicationGVR).Namespace(
		constant.Argocd,
	).List(x, v1.ListOptions{})

	if f != nil {
		if strings.Contains(
			f.Error(),
			"could not find the requested resource",
		) {
			return nil, not_configured.Format(
				"ArgoCD not installed - Application CRD not found",
			)
		}

		return nil, refusal.Classify(f)
	}

	result := []response.ArgocdSummary{}

	for _, app := range apps.Items {
		result = append(
			result,
			response.ArgocdSummary{
				Name: app.GetName(),
				Namespace: unstructured_object.ExtractNestedString(
					app.Object,
					"spec",
					"destination",
					"namespace",
				),
				Sync: unstructured_object.ExtractNestedString(
					app.Object,
					"status",
					"sync",
					"status",
				),
				Health: unstructured_object.ExtractNestedString(
					app.Object,
					"status",
					"health",
					"status",
				),
				Operation: unstructured_object.ExtractNestedString(
					app.Object,
					"status",
					"operationState",
					"phase",
				),
			},
		)
	}

	sort.Slice(
		result,
		func(i, j int) bool {
			return result[i].Name < result[j].Name
		},
	)

	return result, nil
}
