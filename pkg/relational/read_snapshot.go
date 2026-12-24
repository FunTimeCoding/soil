package relational

import (
	"database/sql"
	"gorm.io/gorm"
)

func ReadSnapshot(
	m *gorm.DB,
	read func(*gorm.DB) error,
) error {
	return endCause(
		m,
		m.Transaction(
			read,
			&sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true},
		),
	)
}
