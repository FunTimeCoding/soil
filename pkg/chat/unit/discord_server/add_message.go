package discord_server

import "github.com/disgoorg/snowflake/v2"

func (s *Server) AddMessage(
	channel snowflake.ID,
	identifier snowflake.ID,
	content string,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.messages[channel] = append(
		s.messages[channel],
		&messagePayload{
			Identifier: identifier,
			Channel:    channel,
			Content:    content,
		},
	)
}
