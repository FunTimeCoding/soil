package discord_server

import "github.com/disgoorg/snowflake/v2"

func (s *Server) AddGuild(
	identifier snowflake.ID,
	name string,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.guilds = append(
		s.guilds,
		&guildPayload{Identifier: identifier, Name: name},
	)
}
