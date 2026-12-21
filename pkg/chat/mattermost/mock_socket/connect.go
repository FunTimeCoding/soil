package mock_socket

import (
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/mattermost/mattermost/server/public/model"
	"strings"
)

func (s *Server) Connect() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.client != nil {
		s.client.Close()
	}

	c, e := model.NewWebSocketClient4(
		strings.Replace(s.server.URL, "http://", "ws://", 1),
		"mock",
	)

	if e != nil {
		return unavailable.Format("mattermost mock socket: %s", e.Error())
	}

	s.client = c

	return nil
}
