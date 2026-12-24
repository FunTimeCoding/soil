package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestInterruptedUpsertKeepsEventMetadata(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("holder")
	assert.NoError(
		t,
		s.Store.UpsertEvent(
			t.Context(),
			"holder",
			constant.Complete,
			"Jade",
			map[string]string{constant.Topic: "alfa", "summary": "one"},
		),
	)
	d := s.Store.Database(t.Context())
	assert.NoError(
		t,
		d.Exec(
			`CREATE TRIGGER refuse_metadata BEFORE INSERT ON event_metadata
			BEGIN SELECT RAISE(ABORT, 'refused'); END`,
		).Error,
	)
	e := s.Store.UpsertEvent(
		t.Context(),
		"holder",
		constant.Complete,
		"Jade",
		map[string]string{constant.Topic: "alfa", "summary": "two"},
	)
	var count int64
	assert.NoError(
		t,
		d.Raw("SELECT COUNT(*) FROM event_metadata").Scan(&count).Error,
	)
	assert.Integer(t, int64(2), count)
	assert.Error(t, e)
}
