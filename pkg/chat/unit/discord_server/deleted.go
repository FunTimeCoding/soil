package discord_server

import (
	"github.com/disgoorg/snowflake/v2"
	"slices"
)

func (s *Server) Deleted() []snowflake.ID {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return slices.Clone(s.deleted)
}
