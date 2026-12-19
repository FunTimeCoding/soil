package event

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
	"slices"
)

func deleteIrrelevant(
	x context.Context,
	c face.KubernetesClient,
	v *event.Event,
) bool {
	if slices.Contains(constant.IrrelevantEventReason, v.Reason) {
		c.MustDeleteEventSimple(x, v)

		return true
	}

	return false
}
