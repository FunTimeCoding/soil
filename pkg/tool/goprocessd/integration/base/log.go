package base

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/generated/client"
)

func (t *Tester) Log(
	name string,
	all bool,
) *client.Log {
	result, e := t.Client.GetLog(t.t.Context(), name, all)
	errors.PanicOnError(e)

	return result
}
