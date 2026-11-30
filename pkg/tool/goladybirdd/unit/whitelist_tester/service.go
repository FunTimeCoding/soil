package whitelist_tester

import (
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/whitelist"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/store"
)

func (o *Tester) Service() *whitelist.Service {
	o.t.Helper()

	if o.service == nil {
		m := lite.NewMemory()
		o.t.Cleanup(func() { relational.CloseMapper(m) })
		migrate.AutoMigrate(m)
		o.service = whitelist.New(store.New(m), o.Profile, o.Notifier)
	}

	return o.service
}
