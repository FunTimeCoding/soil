package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (t *Tester) ReplaceArgoApplication(
	name string,
	syncStatus string,
	healthStatus string,
) {
	t.t.Helper()
	errors.Panic(
		t.Dynamic.Resource(constant.ArgocdApplicationGVR).Namespace(
			constant.Argocd,
		).Delete(t.context(), name, v1.DeleteOptions{}),
	)
	t.AddArgoApplication(name, name, syncStatus, healthStatus)
}
