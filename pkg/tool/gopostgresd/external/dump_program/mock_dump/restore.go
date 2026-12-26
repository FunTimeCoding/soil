package mock_dump

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/external/dump_program/mock_dump/restoration"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
)

func (p *Program) Restore(
	_ context.Context,
	_ *postgres_instance.Instance,
	database string,
	path string,
	clean bool,
) error {
	p.Restored = append(p.Restored, restoration.New(database, path, clean))

	return p.Failure
}
