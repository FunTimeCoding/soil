package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_store_tester"
	"testing"
	"time"
)

func TestSeedsOrderedByPosition(t *testing.T) {
	s := seed_store_tester.New(t)
	s.UpsertSeed(
		stringsConstant.LowerCharlie,
		"charlie.md",
		"hash-c",
		"c",
		time.Now(),
	)
	s.UpsertSeed(
		stringsConstant.LowerAlfa,
		"alfa.md",
		"hash-a",
		"a",
		time.Now(),
	)
	s.UpsertSeed(
		stringsConstant.LowerBravo,
		"bravo.md",
		"hash-b",
		"b",
		time.Now(),
	)
	seeds := s.Seeds()
	assert.String(t, "charlie", seeds[0].Name)
	assert.String(t, "alfa", seeds[1].Name)
	assert.String(t, "bravo", seeds[2].Name)
}

func TestSeedsEmptyStore(t *testing.T) {
	s := seed_store_tester.New(t)
	seeds := s.Seeds()
	assert.Count(t, 0, seeds)
}
