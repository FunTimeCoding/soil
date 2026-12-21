package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"gorm.io/gorm"
	"path/filepath"
	"testing"
	"time"
)

func TestReadSnapshotMissesWriteBetweenItsStatements(t *testing.T) {
	m := lite.New(
		logger.New(t.Context()),
		filepath.Join(t.TempDir(), constant.FixtureLiteFile),
	)
	assert.NoError(t, m.Exec(constant.FixtureCreateEvent).Error)
	assert.NoError(
		t,
		m.Exec(
			constant.FixtureInsertEvent,
			stringsConstant.LowerAlfa,
			time.Now(),
		).Error,
	)
	var before, after int
	assert.NoError(
		t,
		relational.ReadSnapshot(
			m,
			func(x *gorm.DB) error {
				if e := x.Raw(constant.FixtureEventCount).Scan(&before).Error; e != nil {
					return e
				}

				if e := m.Exec(
					constant.FixtureInsertEvent,
					stringsConstant.LowerBravo,
					time.Now(),
				).Error; e != nil {
					return e
				}

				return x.Raw(constant.FixtureEventCount).Scan(&after).Error
			},
		),
	)
	assert.Integer(t, 1, before)
	assert.Integer(t, 1, after)
	var total int
	assert.NoError(t, m.Raw(constant.FixtureEventCount).Scan(&total).Error)
	assert.Integer(t, 2, total)
}
