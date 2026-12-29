package runner_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/provision/migrate"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"github.com/funtimecoding/soil/pkg/provision/pause_store"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/provision/types/runner_option"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"time"
)

func (o *Tester) attachPause(
	c *runner_option.Option,
	reason string,
) {
	m := lite.NewMemory()
	o.t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m, "runs")
	migrate.AutoMigratePause(m, "pauses")
	o.Runs = store.New(m, "runs")
	pauses := pause_store.New(m, "pauses")
	p := pause.Stub()
	p.Start = time.Now()
	p.Reason = reason
	_, e := pauses.Set(o.t.Context(), p)
	assert.NoError(o.t, e)
	c.Runs = o.Runs
	c.Pauses = pauses
}
