package mock_dump

import (
	"context"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"os"
)

func (p *Program) Dump(
	_ context.Context,
	i *postgres_instance.Instance,
	path string,
) error {
	p.Dumped = append(p.Dumped, i.Name)

	if e := os.WriteFile(
		path,
		[]byte(i.Database),
		relationalConstant.BackupFileMode,
	); e != nil {
		return e
	}

	return p.Failure
}
