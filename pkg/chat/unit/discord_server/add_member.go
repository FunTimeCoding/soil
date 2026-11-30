package discord_server

import "github.com/disgoorg/snowflake/v2"

func (s *Server) AddMember(
	guild snowflake.ID,
	identifier snowflake.ID,
	username string,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.members[guild] = append(
		s.members[guild],
		&memberPayload{
			User: &userPayload{Identifier: identifier, Username: username},
		},
	)
}
