package service_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
)

func (o *Tester) peers() *pool.Pool[postgres_instance.Instance, *postgres_instance.Instance, *instance_client.Client[face.PostgresClient]] {
	o.t.Helper()

	if o.pool != nil {
		return o.pool
	}

	l := logger.New(o.t.Context())
	o.pool = pool.New(
		o.Inventory(),
		func(i *postgres_instance.Instance) (*instance_client.Client[face.PostgresClient], error) {
			c := o.instances[i.Name]

			return instance_client.New[face.PostgresClient](
				c,
				peer.New(
					join.Colon(constant.InstancePeer, i.Name),
					i.Host,
					c,
					l,
					o.Reporter,
				),
			), nil
		},
	)
	o.t.Cleanup(o.pool.Close)

	return o.pool
}
