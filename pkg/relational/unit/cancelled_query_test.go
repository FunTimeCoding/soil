package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"gorm.io/gorm"
	"testing"
)

func TestCancelledCallerWritesNothing(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	assert.NoError(t, m.Exec("CREATE TABLE alfa (value TEXT)").Error)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	insert := "INSERT INTO alfa (value) VALUES ('bravo')"
	assert.ErrorIs(t, m.WithContext(x).Exec(insert).Error, context.Canceled)
	assert.ErrorIs(
		t,
		relational.WriteSerializable(
			m.WithContext(x),
			func(y *gorm.DB) error {
				return y.Exec(insert).Error
			},
		),
		context.Canceled,
	)
	var rows int64
	assert.NoError(t, m.Table("alfa").Count(&rows).Error)
	assert.Integer(t, 0, rows)
}
