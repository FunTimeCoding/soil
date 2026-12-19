package event

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/check/event/option"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"time"
)

func cleanup(
	x context.Context,
	k face.KubernetesClient,
	o *option.Event,
	age time.Duration,
) {
	if !o.Clean && !k.AutoCleanup() {
		return
	}

	for _, v := range k.MustEventsSimple(x, true, false) {
		deleteOld(x, k, v, age)
	}

	for _, v := range k.MustEventsSimple(x, false, true) {
		if deleteIrrelevant(x, k, v) {
			continue
		}

		deleteOld(x, k, v, age)
	}
}
