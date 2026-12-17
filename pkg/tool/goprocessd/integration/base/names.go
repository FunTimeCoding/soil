package base

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (t *Tester) Names() string {
	v, e := t.Client.ListProcesses(t.t.Context())
	errors.PanicOnError(e)
	var result []string

	for _, p := range v {
		result = append(result, p.Name)
	}

	return join.Comma(result)
}
