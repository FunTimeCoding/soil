package lifecycle

import (
	"github.com/funtimecoding/soil/pkg/lifecycle/constant"
	"slices"
	"time"
)

func (l *Lifecycle) Close() {
	deadline := time.Now().Add(l.grace - constant.InterruptMargin)

	for _, w := range l.drainer {
		w.Close()
	}

	for _, v := range slices.Backward(l.component) {
		v.Close()
	}

	for _, w := range l.drainer {
		w.Drain(deadline)
	}
}
