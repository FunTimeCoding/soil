package refusing_clientset

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/testing"
)

func New(refusal error) *client.Client {
	k := fake.NewClientset()
	k.PrependReactor(
		"*",
		"*",
		func(testing.Action) (bool, runtime.Object, error) {
			return true, nil, refusal
		},
	)
	result, e := client.New(
		&rest.Config{Host: constant.FixtureHost},
		constant.ServiceAccountCluster,
		client.WithClientset(k),
	)
	errors.Panic(e)

	return result
}
