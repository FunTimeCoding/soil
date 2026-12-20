package lifecycle

import "context"

func (l *Lifecycle) Serve(x context.Context) {
	l.Run(x)
	<-x.Done()

	if l.logger != nil {
		l.logger.Structured("lifecycle_stop")
	}

	l.Close()

	if l.logger != nil {
		l.logger.Structured("lifecycle_stopped")
	}
}
