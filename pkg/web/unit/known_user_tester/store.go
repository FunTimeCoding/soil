package known_user_tester

import (
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/migrate"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/store"
)

func (o *Tester) Store() *store.Store {
	if o.store != nil {
		return o.store
	}

	m := lite.NewMemory()
	o.t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	o.store = store.New(m)

	return o.store
}
