package mock_notifier

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
)

func (n *Notifier) Notify(
	_ context.Context,
	f string,
	a ...any,
) {
	if len(a) > 0 {
		f = fmt.Sprintf(f, a...)
	}

	n.Notified = append(n.Notified, key_value.Space(n.prefix, f))
}
