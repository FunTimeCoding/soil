package event

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/check/event/option"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"time"
)

func cleanup(
	k face.KubernetesClient,
	o *option.Event,
	age time.Duration,
) {
	if !o.Clean && !k.AutoCleanup() {
		return
	}

	for _, v := range k.MustEventsSimple(true, false) {
		if deleteOld(k, v, age) {
			continue
		}
	}

	for _, v := range k.MustEventsSimple(false, true) {
		if deleteIrrelevant(k, v) {
			continue
		}

		if deleteOld(k, v, age) {
			continue
		}
	}
}
