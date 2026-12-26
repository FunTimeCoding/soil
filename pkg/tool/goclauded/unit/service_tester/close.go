package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational"
)

func (t *Tester) Close() {
	t.closeOnce.Do(
		func() {
			t.Stop()
			t.memoryGuard.Close()
			t.queryGuard.Close()
			errors.PanicClose(t.searchDatabase)
			relational.CloseMapper(t.Store.Mapper())
		},
	)
}
