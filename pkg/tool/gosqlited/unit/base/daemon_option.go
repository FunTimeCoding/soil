package base

import "github.com/funtimecoding/soil/pkg/tool/gosqlited/option"

func (s *Server) daemonOption() *option.Lite {
	result := option.New()
	result.Inventory = s.Inventory()
	result.BackupDirectory = s.BackupDirectory
	result.Holders = s.Held
	result.Clock = s.Now

	return result
}
