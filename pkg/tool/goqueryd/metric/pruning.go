package metric

import "context"

func (m *Metric) Pruning(
	maintain func(context.Context) (int64, error),
) func(context.Context) []error {
	return func(x context.Context) []error {
		pruned, e := maintain(x)
		m.CountPruned(pruned)

		if e != nil {
			return []error{e}
		}

		return nil
	}
}
