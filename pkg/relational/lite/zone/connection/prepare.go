package connection

import (
	"database/sql/driver"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/relational/constant"
)

func (c *Connection) Prepare(string) (driver.Stmt, error) {
	return nil, unexpected.Format(
		constant.LegacyDriverCallFormat,
		"Prepare",
		"PrepareContext",
	)
}
