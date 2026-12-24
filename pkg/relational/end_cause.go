package relational

import (
	"database/sql"
	"errors"
	"gorm.io/gorm"
)

func endCause(
	m *gorm.DB,
	e error,
) error {
	if !errors.Is(e, sql.ErrTxDone) || m.Statement.Context == nil {
		return e
	}

	if f := m.Statement.Context.Err(); f != nil {
		return f
	}

	return e
}
