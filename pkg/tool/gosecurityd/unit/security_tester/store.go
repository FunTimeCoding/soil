package security_tester

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/store"

func (o *Tester) Store() *store.Store {
	o.t.Helper()

	if o.store == nil {
		o.store = store.New(o.mapper())
	}

	return o.store
}
