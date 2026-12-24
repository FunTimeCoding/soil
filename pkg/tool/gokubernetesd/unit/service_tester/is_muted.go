package service_tester

import "github.com/funtimecoding/soil/pkg/errors"

func (t *Tester) IsMuted(
	reason string,
	message string,
	cluster string,
) bool {
	result, e := t.Service().IsMuted(t.t.Context(), reason, message, cluster)
	errors.Panic(e)

	return result
}
