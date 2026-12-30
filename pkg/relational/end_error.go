package relational

import (
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"gorm.io/gorm"
)

func EndError(
	m *gorm.DB,
	e error,
) error {
	f := endCause(m, e)

	if IsErrorCode(f, constant.SerializationFailure) ||
		IsErrorCode(f, constant.DeadlockDetected) {
		return conflict.Format(constant.ConcurrentWriteFormat, f)
	}

	return f
}
