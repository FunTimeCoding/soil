package base

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/option"
)

func (s *Server) Daemon() *daemon.Daemon {
	s.t.Helper()

	if s.daemon != nil {
		return s.daemon
	}

	o := option.New()
	o.Inventory = s.Inventory()
	o.BackupDirectory = s.BackupDirectory
	o.Holders = s.Held
	o.Clock = s.Now
	s.daemon = daemon.New(o, s.Reporter)
	s.t.Cleanup(s.daemon.Close)

	return s.daemon
}
