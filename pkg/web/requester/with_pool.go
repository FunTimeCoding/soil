package requester

import "github.com/funtimecoding/soil/pkg/web/stall_client/pool"

func (r *Requester) WithPool(p *pool.Pool) *Requester {
	r.pool.Close()
	r.pool = p
	r.poolClient = p.ExchangeClient()

	return r
}
