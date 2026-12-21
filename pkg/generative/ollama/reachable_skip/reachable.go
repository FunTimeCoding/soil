package reachable_skip

import "context"

func (r *reachability) Reachable(x context.Context) bool {
	r.probed.Do(func() { r.reachable = probe(x) })

	return r.reachable
}
