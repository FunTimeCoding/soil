package gateway_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/yaml"
)

func (o *Tester) Add(
	r schema.GroupVersionResource,
	manifest string,
) *Tester {
	o.t.Helper()
	v := &unstructured.Unstructured{}
	b, e := yaml.ToJSON([]byte(manifest))
	assert.NoError(o.t, e)
	assert.NoError(o.t, v.UnmarshalJSON(b))
	_, f := o.dynamic.Resource(r).Namespace(v.GetNamespace()).Create(
		o.t.Context(),
		v,
		v1.CreateOptions{},
	)
	assert.NoError(o.t, f)

	return o
}
