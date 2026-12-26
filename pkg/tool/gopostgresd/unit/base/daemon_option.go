package base

import (
	"github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/external/dump_program/mock_dump"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/option"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
)

func (s *Server) daemonOption() *option.Postgres {
	result := option.New()
	result.Inventory = s.Inventory()
	result.BackupDirectory = s.BackupDirectory
	result.Dump = mock_dump.New()
	result.Client = func(i *postgres_instance.Instance) (face.PostgresClient, error) {
		return s.Instance(i.Name), nil
	}

	return result
}
