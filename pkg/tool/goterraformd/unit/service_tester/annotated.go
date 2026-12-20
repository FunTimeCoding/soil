package service_tester

import (
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/lease"
	"k8s.io/api/coordination/v1"
)

func Annotated(v map[string]string) *lease.Lease {
	return lease.New(
		&v1.Lease{Annotations: v},
		kubernetesConstant.ServiceAccountCluster,
	)
}
