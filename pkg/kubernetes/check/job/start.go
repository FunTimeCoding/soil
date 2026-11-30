package job

import "github.com/funtimecoding/soil/pkg/kubernetes/face"

func start(
	k face.KubernetesClient,
	wait bool,
	namespace string,
	cron string,
	name string,
) {
	deleteJob(k, namespace, name)
	j := createJob(k, namespace, cron, name)

	if wait {
		waitForDone(k, namespace, j.Name)
		printLog(k, namespace, j.Name)
	}
}
