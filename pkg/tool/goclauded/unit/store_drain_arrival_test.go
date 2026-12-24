package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"gorm.io/gorm"
	"testing"
)

func TestEntryQueuedDuringDrainArrivesNext(t *testing.T) {
	s := store_tester.New(t)
	assert.NoError(
		t,
		s.Store.PushQueue(
			t.Context(),
			"holder",
			"Jade",
			constant.QueueMessage,
			"first",
		),
	)
	arrived := false
	assert.NoError(
		t,
		s.Store.Database(t.Context()).Callback().Query().After("gorm:query").Register(
			"arrive",
			func(d *gorm.DB) {
				if arrived || d.Statement.Table != "queue" {
					return
				}

				arrived = true
				assert.NoError(
					t,
					s.Store.PushQueue(
						t.Context(),
						"holder",
						"Jade",
						constant.QueueMessage,
						"second",
					),
				)
			},
		),
	)
	first, e := s.Store.DrainQueue(t.Context(), "holder", "Jade")
	assert.NoError(t, e)
	second, f := s.Store.DrainQueue(t.Context(), "holder", "Jade")
	assert.NoError(t, f)
	assert.Count(t, 1, second)
	assert.Count(t, 1, first)
	assert.True(t, arrived)
}
