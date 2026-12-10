package monitor

import "context"

func (m *Monitor) RunNow(x context.Context) error {
	return m.run(x)
}
