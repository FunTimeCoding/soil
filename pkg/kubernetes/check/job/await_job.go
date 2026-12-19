package job

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"time"
)

func awaitJob(
	x context.Context,
	k face.KubernetesClient,
	namespace string,
	job string,
) {
	console.Line("Sleep before wait")
	time.Sleep(10 * time.Second)
	printJobs(x, k, namespace)
	console.Line("Wait for job")
	errors.PanicOnError(k.AwaitJob(x, namespace, job, 0))
}
