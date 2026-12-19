package job

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
)

func start(
	x context.Context,
	k face.KubernetesClient,
	wait bool,
	namespace string,
	cron string,
	name string,
) {
	deleteJob(x, k, namespace, name)
	j := createJob(x, k, namespace, cron, name)

	if wait {
		awaitJob(x, k, namespace, j.Name)
		printLog(x, k, namespace, j.Name)
	}
}
