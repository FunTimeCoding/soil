package event_subscription

import "context"

func (s *Subscription) Start(x context.Context) {
	s.supervisor.Start(x)
	go func() {
		<-s.supervisor.Done()
		close(s.events)
	}()
}
