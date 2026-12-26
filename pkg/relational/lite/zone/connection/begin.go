package connection

import (
	"database/sql/driver"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/relational/constant"
)

func (c *Connection) Begin() (driver.Tx, error) {
	return nil, unexpected.Format(
		constant.LegacyDriverCallFormat,
		"Begin",
		"BeginTx",
	)
}
