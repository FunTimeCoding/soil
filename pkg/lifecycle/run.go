package lifecycle

import "context"

func (l *Lifecycle) Run(x context.Context) {
	for _, c := range l.component {
		c.Start(x)
	}

	if l.logger != nil {
		l.logger.Structured("lifecycle_start")
	}
}
