package mock_socket

import (
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/gorilla/websocket"
	"github.com/mattermost/mattermost/server/public/model"
	"time"
)

func (s *Server) Post(
	channel string,
	message string,
) {
	s.t.Helper()

	select {
	case <-s.connected:
	case <-time.After(5 * time.Second):
		s.t.Fatal("no socket connected to the mock")
	}

	v, e := model.NewWebSocketEvent(
		model.WebsocketEventPosted,
		"",
		channel,
		"",
		nil,
		"",
	).SetData(
		map[string]any{
			constant.MattermostPostField: notation.Encode(
				&model.Post{ChannelId: channel, Message: message},
				false,
			),
		},
	).ToJSON()

	if e != nil {
		s.t.Fatalf("encode event: %v", e)
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	if f := s.connection.WriteMessage(websocket.TextMessage, v); f != nil {
		s.t.Fatalf("write event: %v", f)
	}
}
