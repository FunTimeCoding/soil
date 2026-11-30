package event

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/kubernetes/check/event/option"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"time"
)

func Check(
	o *option.Event,
	k face.KubernetesClient,
) {
	cleanup(k, o, 7*24*time.Hour)
	events := k.MustEventsSimple(false, true)

	if o.Notation {
		printNotation(events, o)

		return
	}

	f := constant.Dense.Copy()

	for _, e := range events {
		console.Line(e.Format(f))
	}
}
