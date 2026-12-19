package event_subscription

func (s *Subscription) Start() {
	s.supervisor.Start()
	go func() {
		<-s.supervisor.Done()
		close(s.events)
	}()
}
