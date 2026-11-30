package base

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/log/logger"
	credentialFace "github.com/funtimecoding/soil/pkg/tool/gocredentiald/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/option"
	"path/filepath"
)

func (s *Server) Daemon() *daemon.Daemon {
	s.t.Helper()

	if s.daemon == nil {
		o := option.New()
		o.DownloadDirectory = s.t.TempDir()
		o.LitePath = filepath.Join(s.t.TempDir(), "goladybirdd.sqlite")
		o.ProfilePath = s.profile
		o.Client = func(events func(*message.Reply)) face.LadybirdClient {
			s.Client.Listen(events)

			return s.Client
		}

		if s.credential {
			o.Credential = func() credentialFace.Client { return s.Credential }
		}

		s.daemon = daemon.New(o, logger.New(s.t.Context()), s.Reporter)
		s.t.Cleanup(s.daemon.Close)
	}

	return s.daemon
}
