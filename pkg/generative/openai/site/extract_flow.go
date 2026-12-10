package site

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"time"
)

func (s *Site) ExtractFlow(
	x context.Context,
	verbose bool,
) string {
	s.NewChat(x)
	s.clickProfile(x)
	s.clickSettings(x)
	s.clickPersonalize(x)
	s.clickMemories(x)
	time.Sleep(2 * time.Second)
	result := s.readMemories(x)

	if verbose {
		console.Format("Memories: %d\n", len(result))
	}

	s.clickCloseMemories(x)
	s.clickCloseSettings(x)

	return result
}
