package job

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
)

func printJobs(
	k face.KubernetesClient,
	namespace string,
) {
	console.Format("Jobs in %s:\n", namespace)

	for _, j := range k.MustJobs(namespace) {
		console.Format("  %s\n", j.Name)
	}
}
