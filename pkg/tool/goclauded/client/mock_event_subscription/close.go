package mock_event_subscription

func (s *Subscription) Close() {
	s.closeOnce.Do(
		func() {
			if s.events != nil {
				close(s.events)
			}
		},
	)
}
