package mock_socket

import "github.com/mattermost/mattermost/server/public/model"

func (s *Server) WebSocket() *model.WebSocketClient {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.client
}
