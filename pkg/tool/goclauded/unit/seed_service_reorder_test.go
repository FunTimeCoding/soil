package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/discovered_file"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_tracker_tester"
	"testing"
)

func TestSetPositionNotifies(t *testing.T) {
	s := seed_tracker_tester.New(t)
	s.Sync(
		[]discovered_file.File{
			{
				Name:        stringsConstant.LowerAlfa,
				Path:        "alfa.md",
				ContentHash: "a",
				Content:     "a",
			},
			{
				Name:        stringsConstant.LowerBravo,
				Path:        "bravo.md",
				ContentHash: "b",
				Content:     "b",
			},
			{
				Name:        stringsConstant.LowerCharlie,
				Path:        "charlie.md",
				ContentHash: "c",
				Content:     "c",
			},
		},
	)
	s.Notifier.Reset()
	s.SetPosition(s.Seeds()[2].Identifier, 1)
	assert.True(t, s.Notifier.Notified > 0)
	assert.String(t, "charlie", s.Seeds()[0].Name)
}

func TestReorderNotifies(t *testing.T) {
	s := seed_tracker_tester.New(t)
	s.Sync(
		[]discovered_file.File{
			{
				Name:        stringsConstant.LowerAlfa,
				Path:        "alfa.md",
				ContentHash: "a",
				Content:     "a",
			},
			{
				Name:        stringsConstant.LowerBravo,
				Path:        "bravo.md",
				ContentHash: "b",
				Content:     "b",
			},
		},
	)
	seeds := s.Seeds()
	s.Notifier.Reset()
	s.Reorder([]uint{seeds[1].Identifier, seeds[0].Identifier})
	assert.True(t, s.Notifier.Notified > 0)
	assert.String(t, "bravo", s.Seeds()[0].Name)
}
