package base

import (
	"github.com/funtimecoding/soil/pkg/jellyfin/face"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/option"
)

func (s *Server) daemonOption() *option.Jellyfin {
	result := option.New()
	result.Source = func() face.JellyfinClient { return s.Source }

	return result
}
