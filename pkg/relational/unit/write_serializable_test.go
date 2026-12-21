package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"testing"
)

func TestWriteSerializableAnswersSerializationFailureAsConflict(t *testing.T) {
	calls := 0
	e := relational.WriteSerializable(
		lite.NewMemory(),
		func(*gorm.DB) error {
			calls++

			return &pgconn.PgError{Code: constant.SerializationFailure}
		},
	)
	assert.True(t, conflict.Is(e))
	assert.Integer(t, 1, calls)
}

func TestWriteSerializableAnswersDeadlockAsConflict(t *testing.T) {
	e := relational.WriteSerializable(
		lite.NewMemory(),
		func(*gorm.DB) error {
			return &pgconn.PgError{Code: constant.DeadlockDetected}
		},
	)
	assert.True(t, conflict.Is(e))
}

func TestWriteSerializableReturnsOtherErrorsUnchanged(t *testing.T) {
	e := relational.WriteSerializable(
		lite.NewMemory(),
		func(*gorm.DB) error {
			return unexpected.Format("alfa")
		},
	)
	assert.True(t, unexpected.Is(e))
	assert.False(t, conflict.Is(e))
}

func TestWriteSerializableCommits(t *testing.T) {
	m := lite.NewMemory()
	assert.NoError(t, m.Exec(constant.FixtureCreateEvent).Error)
	assert.NoError(
		t,
		relational.WriteSerializable(
			m,
			func(x *gorm.DB) error {
				return x.Exec(
					constant.FixtureInsertEvent,
					"alfa",
					"2026-12-20T00:00:00Z",
				).Error
			},
		),
	)
	var count int
	assert.NoError(t, m.Raw(constant.FixtureEventCount).Scan(&count).Error)
	assert.Integer(t, 1, count)
}
