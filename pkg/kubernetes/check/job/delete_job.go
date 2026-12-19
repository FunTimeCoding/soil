package job

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
)

func deleteJob(
	x context.Context,
	k face.KubernetesClient,
	namespace string,
	name string,
) {
	console.Format("Delete job %s in %s\n", name, namespace)
	j, e := k.Job(x, namespace, name)

	if not_found.Is(e) {
		return
	}

	errors.PanicOnError(e)
	console.Format("  %s\n", j.Name)
	k.MustDeleteJobWatch(x, namespace, j.Name)
}
