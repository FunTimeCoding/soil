package store_tester

import (
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/store"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)

	return &Tester{t: t, mapper: m, Events: store.New(m)}
}
