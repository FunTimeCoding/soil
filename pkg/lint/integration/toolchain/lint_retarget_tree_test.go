package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/lint/types/move_set"
	"github.com/funtimecoding/soil/pkg/lint/types/path_move"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"path/filepath"
	"testing"
)

func TestRetargetTreeRewritesOnlyWhatMentionsMove(t *testing.T) {
	d := t.TempDir()
	note := "See `pkg/alfa/run.go` and `pkg/bravo/stay.go`.\n"
	system_tester.New(t).Write(d, "doc/note.md", note)
	system_tester.New(t).Write(d, "doc/other.md", "Nothing to move here.\n")
	system_tester.New(t).Write(d, "pkg/alfa/run.go", "package alfa\n")
	system_tester.New(t).Write(d, "pkg/bravo/stay.go", "package bravo\n")
	documents := lint.RetargetTree(
		t.Context(),
		d,
		move_set.New(
			[]*path_move.Move{path_move.New("pkg/alfa", "pkg/charlie")},
			nil,
		),
	)
	assert.Count(t, 1, documents)
	assert.String(t, "doc/note.md", documents[0].Path)
	assert.String(
		t,
		"See `pkg/charlie/run.go` and `pkg/bravo/stay.go`.\n",
		documents[0].Content,
	)
	assert.Count(t, 1, documents[0].Changes)
	assert.String(t, note, system.MustReadFile(d, "doc/note.md"))
}

func TestRetargetFilesSkipsDocumentDeletedAfterWalk(t *testing.T) {
	d := t.TempDir()
	note := "See `pkg/alfa/run.go`.\n"
	system_tester.New(t).Write(d, "doc/gone.md", note)
	system_tester.New(t).Write(d, "doc/note.md", note)
	system_tester.New(t).Write(d, "pkg/alfa/run.go", "package alfa\n")
	o := option.New("", false)
	o.Metadata = true
	repository, _ := lint.Walk(d, o)
	system.RemoveFile(filepath.Join(d, "doc/gone.md"))
	documents := lint.RetargetFiles(
		t.Context(),
		repository,
		o,
		[]string{"doc/gone.md", "doc/note.md"},
		move_set.New(
			[]*path_move.Move{path_move.New("pkg/alfa", "pkg/charlie")},
			nil,
		),
	)
	assert.Count(t, 1, documents)
	assert.String(t, "doc/note.md", documents[0].Path)
}
