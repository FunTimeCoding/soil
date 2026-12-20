package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/unit/recovering_clientset"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"testing"
)

func TestUnreachableClusterFailsFastWithoutBeingCalledAgain(t *testing.T) {
	v := service_tester.New(t)
	v.RefuseAll(outage_tester.RefusedDial())
	list := request.List{ResourceType: "pod", Namespace: "default"}
	_, e := v.Service().ListResources(t.Context(), "test", list)
	assert.True(t, unavailable.Is(e))
	calls := v.DynamicCalls()
	_, f := v.Service().ListResources(t.Context(), "test", list)
	assert.True(t, unavailable.Is(f))
	assert.StringContains(t, "kubernetes:test unreachable since", f.Error())
	assert.Integer(t, calls, v.DynamicCalls())
}

func TestOneUnreachableClusterLeavesOthersAnswering(t *testing.T) {
	down := service_tester.New(t)
	down.RefuseAll(outage_tester.RefusedDial())
	up := service_tester.New(t)
	s := service_tester.New(
		t,
		service_tester.WithClusters(
			map[string]*cluster_client.Client{
				"test": down.Cluster,
				"lima": up.Cluster,
			},
		),
	).Service()
	list := request.List{ResourceType: "pod", Namespace: "default"}
	_, e := s.ListResources(t.Context(), "test", list)
	assert.True(t, unavailable.Is(e))
	_, f := s.ListResources(t.Context(), "lima", list)
	assert.FatalOnError(t, f)
}

func TestClusterThatFailsDiscoveryRecoversOnNextCall(t *testing.T) {
	c := cluster_client.New(
		"mike",
		recovering_clientset.New(
			1,
			[]*v1.APIResourceList{
				{
					GroupVersion: "v1",
					APIResources: []v1.APIResource{
						{Name: "pods", Namespaced: true, Kind: "Pod"},
					},
				},
			},
		),
		nil,
		nil,
	)
	_, _, e := c.ResolveResource("pod")
	assert.Error(t, e)
	_, namespaced, f := c.ResolveResource("pod")
	assert.FatalOnError(t, f)
	assert.True(t, namespaced)
}
