package session_tester

import "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"

func (s *Session) Announce(topic string) string {
	s.t.Helper()

	return s.Client.MustCallTool(
		constant.Announce,
		map[string]any{constant.Topic: topic},
	)
}
