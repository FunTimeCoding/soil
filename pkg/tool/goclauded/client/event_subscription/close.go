package event_subscription

func (s *Subscription) Close() {
	s.supervisor.Close()
}
