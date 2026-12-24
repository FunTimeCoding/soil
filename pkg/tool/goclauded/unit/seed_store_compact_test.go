package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_store_tester"
	"testing"
	"time"
)

func TestCompactClosesGaps(t *testing.T) {
	s := seed_store_tester.New(t)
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
	s.UpsertSeed(
		stringsConstant.LowerCharlie,
		"charlie.md",
		"hash-c",
		"c",
		time.Now(),
	)
	s.RemoveMissing([]string{"alfa.md", "charlie.md"})
	s.Compact()
	seeds := s.Seeds()
	assert.Count(t, 2, seeds)
	assert.Integer(t, 1, seeds[0].Position)
	assert.Integer(t, 2, seeds[1].Position)
	assert.String(t, "alfa", seeds[0].Name)
	assert.String(t, "charlie", seeds[1].Name)
}

func TestCompactNoOpWhenSequential(t *testing.T) {
	s := seed_store_tester.New(t)
	s.ThreeSeeds()
	s.Compact()
	seeds := s.Seeds()
	assert.Integer(t, 1, seeds[0].Position)
	assert.Integer(t, 2, seeds[1].Position)
	assert.Integer(t, 3, seeds[2].Position)
}

func TestCompactEmptyStore(t *testing.T) {
	s := seed_store_tester.New(t)
	s.Compact()
	seeds := s.Seeds()
	assert.Count(t, 0, seeds)
}

func TestCompactPreservesOrder(t *testing.T) {
	s := seed_store_tester.New(t)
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
	s.UpsertSeed(
		stringsConstant.LowerCharlie,
		"charlie.md",
		"hash-c",
		"c",
		time.Now(),
	)
	s.UpsertSeed(
		stringsConstant.LowerDelta,
		"delta.md",
		"hash-d",
		"d",
		time.Now(),
	)
	s.RemoveMissing([]string{"alfa.md", "delta.md"})
	s.Compact()
	seeds := s.Seeds()
	assert.Count(t, 2, seeds)
	assert.String(t, "alfa", seeds[0].Name)
	assert.String(t, "delta", seeds[1].Name)
	assert.Integer(t, 1, seeds[0].Position)
	assert.Integer(t, 2, seeds[1].Position)
}
