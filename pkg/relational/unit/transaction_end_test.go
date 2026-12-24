package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/relational/unit/transaction_tester"
	"gorm.io/gorm"
	"path/filepath"
	"testing"
)

func TestSnapshotEndedByCallerAnswersCancellation(t *testing.T) {
	m := lite.New(
		logger.New(t.Context()),
		filepath.Join(t.TempDir(), constant.FixtureLiteFile),
	)
	assert.NoError(t, m.Exec(constant.FixtureCreateEvent).Error)
	x, cancel := context.WithCancel(t.Context())
	e := relational.ReadSnapshot(
		m.WithContext(x),
		func(d *gorm.DB) error {
			cancel()
			transaction_tester.AwaitRolledBack(t, d)

			return nil
		},
	)
	assert.ErrorIs(t, e, context.Canceled)
}

func TestWriteEndedByCallerAnswersCancellation(t *testing.T) {
	m := lite.New(
		logger.New(t.Context()),
		filepath.Join(t.TempDir(), constant.FixtureLiteFile),
	)
	assert.NoError(t, m.Exec(constant.FixtureCreateEvent).Error)
	x, cancel := context.WithCancel(t.Context())
	e := relational.WriteSerializable(
		m.WithContext(x),
		func(d *gorm.DB) error {
			cancel()
			transaction_tester.AwaitRolledBack(t, d)

			return nil
		},
	)
	assert.ErrorIs(t, e, context.Canceled)
}
