package reconciler

import "context"

func (r *Reconciler) Reconcile(x context.Context) {
	for _, hypervisor := range r.inventory.Names() {
		p, e := r.service.Reconcile(x, hypervisor, false, true)

		if e != nil {
			r.fail(hypervisor, e)

			continue
		}

		for _, c := range p.Changes {
			r.logger.Plain(
				"reconcile %s: %s %s -> %s",
				hypervisor,
				c.Name,
				c.Old,
				c.New,
			)
		}
	}
}
