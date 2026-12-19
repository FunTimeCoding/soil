package event_subscription

import "github.com/funtimecoding/soil/pkg/face"

func (s *Subscription) Peer() face.Peer {
	return s.supervisor
}
