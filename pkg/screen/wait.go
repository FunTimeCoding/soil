package screen

import "time"

func (s *Screen) wait(
	condition func() bool,
	limit time.Duration,
) bool {
	deadline := time.Now().Add(limit)
	timer := time.AfterFunc(limit, s.wake)
	defer timer.Stop()

	for !condition() {
		if !time.Now().Before(deadline) {
			return false
		}

		s.changed.Wait()
	}

	return true
}
