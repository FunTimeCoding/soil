package cluster_set

import "context"

func (s *Set) Reachable(x context.Context) error {
	for _, c := range s.members() {
		if e := c.Reachable(x); e != nil {
			return e
		}
	}

	return nil
}
