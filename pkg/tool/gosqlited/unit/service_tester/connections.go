package service_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/option"
)

func (o *Tester) connections() *pool.Pool[instance.Instance, *instance.Instance, face.Connection] {
	o.t.Helper()

	if o.pool != nil {
		return o.pool
	}

	o.pool = pool.New(o.Inventory(), option.Connect)
	o.t.Cleanup(o.pool.Close)

	return o.pool
}
