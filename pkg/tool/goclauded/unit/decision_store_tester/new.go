package decision_store_tester

import (
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store"
	"testing"
	"time"
)

func New(t *testing.T) *Tester {
	t.Helper()
	c := clock_tester.New(time.Now().UTC())
	d := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(d) })
	migrate.AutoMigrate(d)

	return &Tester{Store: store.New(d, c.Now), t: t, clock: c, mapper: d}
}
