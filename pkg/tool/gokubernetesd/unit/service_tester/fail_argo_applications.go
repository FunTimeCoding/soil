package service_tester

import (
	"errors"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/testing"
)

func (t *Tester) FailArgoApplications(reason string) {
	t.Dynamic.PrependReactor(
		soil.List,
		constant.ArgocdApplicationGVR.Resource,
		func(testing.Action) (bool, runtime.Object, error) {
			return true, nil, errors.New(reason)
		},
	)
}
