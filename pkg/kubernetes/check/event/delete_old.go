package event

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
	"time"
)

func deleteOld(
	c face.KubernetesClient,
	v *event.Event,
	age time.Duration,
) {
	if v.Age() > age {
		c.MustDeleteEventSimple(v)
	}
}
