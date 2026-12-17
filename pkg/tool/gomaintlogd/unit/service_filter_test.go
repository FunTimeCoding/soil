package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/filter"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/service_tester"
	"testing"
)

func TestEntriesFilterOnSystem(t *testing.T) {
	o := service_tester.New(t)
	o.SeedEntries()
	f := filter.New()
	f.System = "worker1"
	entries, e := o.Service.Entries(f)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, entries)
	assert.String(t, "restart", entries[0].Action)
	f.System = "worker2"
	entries, e = o.Service.Entries(f)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, entries)
}

func TestEntriesFilterOnActor(t *testing.T) {
	o := service_tester.New(t)
	o.SeedEntries()
	f := filter.New()
	f.Actor = "alice"
	entries, e := o.Service.Entries(f)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, entries)
	f.Actor = "bob"
	entries, e = o.Service.Entries(f)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, entries)
	assert.String(t, "backup", entries[0].Action)
}

func TestEntriesFilterOnService(t *testing.T) {
	o := service_tester.New(t)
	o.SeedEntries()
	f := filter.New()
	f.Service = "nginx"
	entries, e := o.Service.Entries(f)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, entries)
	f.Service = "postgres"
	entries, e = o.Service.Entries(f)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, entries)
}

func TestEntriesFilterOnActorAndSystem(t *testing.T) {
	o := service_tester.New(t)
	o.SeedEntries()
	f := filter.New()
	f.Actor = "alice"
	f.System = "worker2"
	entries, e := o.Service.Entries(f)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, entries)
	assert.String(t, "deploy", entries[0].Action)
}

func TestEntriesFilterOnUnknownActor(t *testing.T) {
	o := service_tester.New(t)
	o.SeedEntries()
	f := filter.New()
	f.Actor = "nobody"
	entries, e := o.Service.Entries(f)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, entries)
}
