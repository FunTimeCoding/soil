package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/schema_tester"
	"testing"
	"time"
)

func TestMigrationKeepsObserveTimes(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	moment := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	w := workload.Stub()
	assert.NoError(t, d.First(w).Error)
	assert.True(t, w.ObserveTime.Equal(moment))
	l := lease.Stub()
	assert.NoError(t, d.First(l).Error)
	assert.True(t, l.ObserveTime.Equal(moment))
	r := dependency.Stub()
	assert.NoError(t, d.First(r).Error)
	assert.True(t, r.ObserveTime.Equal(moment))

	for _, m := range []any{w, l, r} {
		assert.False(
			t,
			d.Migrator().HasColumn(m, constant.OldObserveTimeColumn),
		)
	}
}

func TestMigrationKeepsPowerStateTimes(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	moment := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	p := power_state.Stub()
	assert.NoError(t, d.First(p).Error)
	assert.True(t, p.StartTime.Equal(moment))
	assert.True(t, p.ObserveTime.Equal(moment))
	assert.False(t, d.Migrator().HasColumn(p, constant.OldStartTimeColumn))
	assert.False(t, d.Migrator().HasColumn(p, constant.OldObserveTimeColumn))
}
