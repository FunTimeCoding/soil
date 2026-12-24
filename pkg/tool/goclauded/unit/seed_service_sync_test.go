package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/discovered_file"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_tracker_tester"
	"testing"
)

func TestSyncAddsNewFiles(t *testing.T) {
	s := seed_tracker_tester.New(t)
	s.Sync(
		[]discovered_file.File{
			{
				Name:        stringsConstant.LowerAlfa,
				Path:        "alfa.md",
				ContentHash: "hash-a",
				Content:     "a",
			},
			{
				Name:        stringsConstant.LowerBravo,
				Path:        "bravo.md",
				ContentHash: "hash-b",
				Content:     "b",
			},
		},
	)
	seeds := s.Seeds()
	assert.Count(t, 2, seeds)
	assert.String(t, "alfa", seeds[0].Name)
	assert.String(t, "bravo", seeds[1].Name)
	assert.True(t, s.Notifier.Notified > 0)
}

func TestSyncRemovesDeletedFiles(t *testing.T) {
	s := seed_tracker_tester.New(t)
	s.Sync(
		[]discovered_file.File{
			{
				Name:        stringsConstant.LowerAlfa,
				Path:        "alfa.md",
				ContentHash: "hash-a",
				Content:     "a",
			},
			{
				Name:        stringsConstant.LowerBravo,
				Path:        "bravo.md",
				ContentHash: "hash-b",
				Content:     "b",
			},
		},
	)
	s.Notifier.Reset()
	s.Sync(
		[]discovered_file.File{
			{
				Name:        stringsConstant.LowerAlfa,
				Path:        "alfa.md",
				ContentHash: "hash-a",
				Content:     "a",
			},
		},
	)
	seeds := s.Seeds()
	assert.Count(t, 1, seeds)
	assert.String(t, "alfa", seeds[0].Name)
	assert.True(t, s.Notifier.Notified > 0)
}

func TestSyncUpdatesContent(t *testing.T) {
	s := seed_tracker_tester.New(t)
	s.Sync(
		[]discovered_file.File{
			{
				Name:        stringsConstant.LowerAlfa,
				Path:        "alfa.md",
				ContentHash: "hash-1",
				Content:     "old",
			},
		},
	)
	s.Sync(
		[]discovered_file.File{
			{
				Name:        stringsConstant.LowerAlfa,
				Path:        "alfa.md",
				ContentHash: "hash-2",
				Content:     "new",
			},
		},
	)
	seeds := s.Seeds()
	assert.String(t, "new", seeds[0].Content)
}

func TestSyncPreservesPositionOnUpdate(t *testing.T) {
	s := seed_tracker_tester.New(t)
	s.Sync(
		[]discovered_file.File{
			{
				Name:        stringsConstant.LowerAlfa,
				Path:        "alfa.md",
				ContentHash: "hash-a",
				Content:     "a",
			},
			{
				Name:        stringsConstant.LowerBravo,
				Path:        "bravo.md",
				ContentHash: "hash-b",
				Content:     "b",
			},
		},
	)
	s.SetPosition(s.Seeds()[1].Identifier, 1)
	s.Sync(
		[]discovered_file.File{
			{
				Name:        stringsConstant.LowerAlfa,
				Path:        "alfa.md",
				ContentHash: "hash-a2",
				Content:     "a2",
			},
			{
				Name:        stringsConstant.LowerBravo,
				Path:        "bravo.md",
				ContentHash: "hash-b",
				Content:     "b",
			},
		},
	)
	seeds := s.Seeds()
	assert.String(t, "bravo", seeds[0].Name)
	assert.String(t, "alfa", seeds[1].Name)
}
