package relational

import (
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"gorm.io/gorm"
)

func WriteSerializable(
	m *gorm.DB,
	write func(*gorm.DB) error,
) error {
	e := endCause(
		m,
		m.Transaction(write, &sql.TxOptions{Isolation: sql.LevelSerializable}),
	)

	if IsErrorCode(e, constant.SerializationFailure) ||
		IsErrorCode(e, constant.DeadlockDetected) {
		return conflict.Format(constant.ConcurrentWriteFormat, e)
	}

	return e
}
