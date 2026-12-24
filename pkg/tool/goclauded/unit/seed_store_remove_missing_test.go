package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_store_tester"
	"testing"
)

func TestRemoveMissingDeletesAbsentPaths(t *testing.T) {
	s := seed_store_tester.New(t)
	s.ThreeSeeds()
	s.RemoveMissing([]string{"alfa.md", "charlie.md"})
	seeds := s.Seeds()
	assert.Count(t, 2, seeds)
	assert.String(t, "alfa", seeds[0].Name)
	assert.String(t, "charlie", seeds[1].Name)
}

func TestRemoveMissingEmptyListClearsAll(t *testing.T) {
	s := seed_store_tester.New(t)
	s.ThreeSeeds()
	s.RemoveMissing([]string{})
	seeds := s.Seeds()
	assert.Count(t, 0, seeds)
}

func TestRemoveMissingNilClearsAll(t *testing.T) {
	s := seed_store_tester.New(t)
	s.ThreeSeeds()
	s.RemoveMissing(nil)
	seeds := s.Seeds()
	assert.Count(t, 0, seeds)
}
