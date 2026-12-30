package relational

import (
	"database/sql"
	"gorm.io/gorm"
)

func WriteSerializable(
	m *gorm.DB,
	write func(*gorm.DB) error,
) error {
	return EndError(
		m,
		m.Transaction(write, &sql.TxOptions{Isolation: sql.LevelSerializable}),
	)
}
