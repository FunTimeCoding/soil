package gorenovate

import (
	"github.com/funtimecoding/soil/pkg/console"
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
)

func Run(
	k face.KubernetesClient,
	directory string,
) bool {
	var missing []string

	if c := parseConfiguration(directory); c != nil {
		missing = missingFiles(directory, c)

		for _, f := range missing {
			console.Format("matchFiles not found: %s\n", f)
		}
	}

	f := kubernetesConstant.Format

	for _, j := range k.MustCronJobs(kubernetesConstant.RenovateNamespace) {
		console.Format("CronJob: %s\n", j.Format(f))
	}

	for _, j := range k.MustJobs(kubernetesConstant.RenovateNamespace) {
		console.Format("Job: %s\n", j.Format(f))
	}

	return len(missing) > 0
}
