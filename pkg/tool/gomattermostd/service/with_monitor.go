package service

import "github.com/funtimecoding/soil/pkg/tool/gomattermostd/worker/topic_runner"

func (s *Service) WithMonitor(m *topic_runner.Runner) *Service {
	s.monitor = m

	return s
}
