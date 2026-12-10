package service_tester

import "github.com/funtimecoding/soil/pkg/notation"

func (o *Tester) SavedModel(identifier string) string {
	o.t.Helper()

	return string(notation.Marshal(o.Client.Saved(identifier)))
}
