package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_store_tester"
	"testing"
)

func TestReorderReverses(t *testing.T) {
	s := seed_store_tester.New(t)
	s.ThreeSeeds()
	seeds := s.Seeds()
	s.Reorder(
		[]uint{seeds[2].Identifier, seeds[1].Identifier, seeds[0].Identifier},
	)
	after := s.Seeds()
	assert.String(t, "charlie", after[0].Name)
	assert.String(t, "bravo", after[1].Name)
	assert.String(t, "alfa", after[2].Name)
	assert.Integer(t, 1, after[0].Position)
	assert.Integer(t, 2, after[1].Position)
	assert.Integer(t, 3, after[2].Position)
}
