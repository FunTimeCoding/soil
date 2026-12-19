package event

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
	"time"
)

func deleteOld(
	x context.Context,
	c face.KubernetesClient,
	v *event.Event,
	age time.Duration,
) {
	if v.Age() > age {
		c.MustDeleteEventSimple(x, v)
	}
}
