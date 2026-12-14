package base

import (
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/option"
	"time"
)

func (s *Server) daemonOption() *option.Sprout {
	n := notifier.New()
	result := option.New()
	result.LitePath = s.litePath
	result.Clock = time.Now
	result.Notifier = func() face.EventNotifier { return n }
	result.SeedDirectory = s.seedDirectory

	return result
}
