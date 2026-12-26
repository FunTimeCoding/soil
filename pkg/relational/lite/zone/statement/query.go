package statement

import (
	"database/sql/driver"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/relational/constant"
)

func (s *Statement) Query([]driver.Value) (driver.Rows, error) {
	return nil, unexpected.Format(
		constant.LegacyDriverCallFormat,
		"Query",
		"QueryContext",
	)
}
