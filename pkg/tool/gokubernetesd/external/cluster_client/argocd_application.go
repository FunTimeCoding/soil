package cluster_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/domain/unstructured_object"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/argocd_detail"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Client) ArgocdApplication(
	x context.Context,
	name string,
	unfiltered bool,
) (*argocd_detail.Detail, error) {
	app, f := c.Dynamic().Resource(constant.ArgocdApplicationGVR).Namespace(
		constant.Argocd,
	).Get(x, name, v1.GetOptions{})

	if f != nil {
		return nil, refusal.Classify(f)
	}

	filtered := unstructured_object.FilterObject(app.Object, unfiltered)
	syncStatus := unstructured_object.ExtractNestedString(
		app.Object,
		"status",
		"sync",
		"status",
	)

	if syncStatus == kubernetesConstant.ArgocdSyncSynced && !unfiltered {
		unstructured_object.StripArgocdNoise(
			filtered.Object,
			&filtered.Filtered,
		)
	}

	return argocd_detail.New(filtered.Object, filtered.Filtered), nil
}
