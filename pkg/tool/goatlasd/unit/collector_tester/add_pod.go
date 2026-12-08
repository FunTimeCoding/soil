package collector_tester

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/client/mock_client"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/pod"
	"k8s.io/api/core/v1"
)

func AddPod(
	f *mock_client.Client,
	name string,
	namespace string,
	node string,
	labels map[string]string,
) {
	f.PodList = append(
		f.PodList,
		pod.New(
			&v1.Pod{
				Name:      name,
				Namespace: namespace,
				Labels:    labels,
				Spec: v1.PodSpec{
					NodeName:   node,
					Containers: []v1.Container{{Name: name}},
				},
			},
			"",
		),
	)
}
