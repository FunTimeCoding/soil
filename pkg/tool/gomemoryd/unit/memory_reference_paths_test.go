package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/domain/memory_reference"
	"testing"
)

func TestPathsNormalizedAsWritten(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"tmp/_session/alfa-2026-11-01/probe.go",
			"tmp/_session/bravo-2026-11-02",
			"../soil/tmp/_session/charlie-2026-11-03/run.sh",
		},
		memory_reference.Paths(
			join.NewLine(
				[]string{
					"Read `tmp/_session/alfa-2026-11-01/probe.go:12` and `./tmp/_session/bravo-2026-11-02/`.",
					"Then `../soil/tmp/_session/charlie-2026-11-03/run.sh`, not tmp/_session/delta/ in prose, `https://example.org/tmp/x` or `memory://default/tmp/y`.",
					"tmp/_session/echo/x.go:`probe`",
				},
			),
			nil,
		),
	)
}

func TestPathsBareNameJoinedToEachBase(t *testing.T) {
	assert.Strings(
		t,
		[]string{"tmp/_session/alfa-2026-11-01/notes.md", "doc/notes.md"},
		memory_reference.Paths(
			"See `notes.md`.",
			[]string{"tmp/_session/alfa-2026-11-01", "doc"},
		),
	)
}

func TestPathsBareNameWithoutBaseSkipped(t *testing.T) {
	assert.Count(t, 0, memory_reference.Paths("See `notes.md`.", nil))
}
