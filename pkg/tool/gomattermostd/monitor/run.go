package monitor

import "context"

func (m *Monitor) run(x context.Context) error {
	return m.guard.Attempt(
		x,
		func(y context.Context) error {
			if e := m.initialize(y); e != nil {
				return e
			}

			if e := m.refreshCache(y); e != nil {
				return e
			}

			for _, name := range m.configuration.Channels {
				if f := m.processChannel(y, name); f != nil {
					return f
				}
			}

			return nil
		},
	)
}
