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
) bool {
	if v.Age() > age {
		c.MustDeleteEventSimple(v)

		return true
	}

	return false
}
