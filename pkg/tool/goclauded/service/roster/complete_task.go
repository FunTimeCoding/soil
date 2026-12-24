package roster

import "context"

func (s *Service) CompleteTask(x context.Context, name string) (string, error) {
	topic, e := s.store.CompleteTask(x, name)

	if e != nil {
		return "", e
	}

	if topic != "" {
		s.notify()
	}

	return topic, nil
}
