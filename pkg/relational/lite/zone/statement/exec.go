package statement

import (
	"database/sql/driver"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/relational/constant"
)

func (s *Statement) Exec([]driver.Value) (driver.Result, error) {
	return nil, unexpected.Format(
		constant.LegacyDriverCallFormat,
		"Exec",
		"ExecContext",
	)
}
