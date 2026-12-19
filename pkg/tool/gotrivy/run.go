package gotrivy

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
)

func Run(x context.Context, k face.KubernetesClient) {
	f := kubernetesConstant.Format

	for _, j := range k.MustCronJobs(x, kubernetesConstant.TrivyNamespace) {
		console.Format("CronJob: %s\n", j.Format(f))
	}

	for _, j := range k.MustJobs(x, kubernetesConstant.TrivyNamespace) {
		console.Format("Job: %s\n", j.Format(f))
	}
}
