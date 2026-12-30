package service

import (
	"cmp"
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/response"
)

func unreconciledReason(a response.ArgocdSummary) string {
	var result []string

	if a.Sync != kubernetesConstant.ArgocdSyncSynced {
		result = append(
			result,
			cmp.Or(a.Sync, kubernetesConstant.ArgocdStateUnknown),
		)
	}

	if a.Health != kubernetesConstant.ArgocdHealthHealthy &&
		a.Health != kubernetesConstant.ArgocdHealthSuspended {
		result = append(
			result,
			cmp.Or(a.Health, kubernetesConstant.ArgocdStateUnknown),
		)
	}

	return join.CommaSpace(result)
}
