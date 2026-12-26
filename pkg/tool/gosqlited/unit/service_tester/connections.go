package service_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/option"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
)

func (o *Tester) connections() *pool.Pool[sqlite_instance.Instance, *sqlite_instance.Instance, face.Connection] {
	o.t.Helper()

	if o.pool != nil {
		return o.pool
	}

	o.pool = pool.New(o.Inventory(), option.Connect)
	o.t.Cleanup(o.pool.Close)

	return o.pool
}
