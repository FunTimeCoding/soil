package job

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
)

func printJobs(
	x context.Context,
	k face.KubernetesClient,
	namespace string,
) {
	console.Format("Jobs in %s:\n", namespace)

	for _, j := range k.MustJobs(x, namespace) {
		console.Format("  %s\n", j.Name)
	}
}
