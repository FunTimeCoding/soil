package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_store_tester"
	"gorm.io/gorm"
	"testing"
)

func TestInterruptedSetPositionKeepsOrder(t *testing.T) {
	s := seed_store_tester.New(t)
	s.ThreeSeeds()
	seeds := s.Seeds()
	updates := 0
	assert.NoError(
		t,
		s.Mapper().Callback().Update().Before("gorm:update").Register(
			"interrupt",
			func(d *gorm.DB) {
				updates++

				if updates == 2 {
					d.Error = errors.New("interrupted")
				}
			},
		),
	)
	e := s.Store.SetPosition(t.Context(), seeds[2].Identifier, 1)
	after := s.Seeds()
	assert.Count(t, 3, after)

	for i, v := range after {
		assert.Integer(t, i+1, v.Position)
		assert.String(t, seeds[i].Name, v.Name)
	}

	assert.Error(t, e)
}
