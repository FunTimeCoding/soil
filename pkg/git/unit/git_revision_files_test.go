package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/git/repository_tester"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
	"testing"
)

func TestRevisionFilesReadCommittedTree(t *testing.T) {
	r := repository_tester.New(t)
	r.Write("alfa.go", "package alfa\n")
	r.Commit(t.Context(), "alfa")
	r.Write("alfa.go", "package alfa\n\nvar Bravo = 1\n")
	repository_tester.Command(t.Context(), r.Clone, "add", "alfa.go")
	files, e := git.RevisionFiles(
		r.Clone,
		constant.HeadReference,
		system.IsGoFile,
	)
	assert.NoError(t, e)
	assert.Any(t, map[string][]byte{"alfa.go": []byte("package alfa\n")}, files)
}

func TestIndexFilesReadStagedContent(t *testing.T) {
	r := repository_tester.New(t)
	r.Write("alfa.go", "package alfa\n")
	r.Commit(t.Context(), "alfa")
	r.Write("alfa.go", "package alfa\n\nvar Bravo = 1\n")
	repository_tester.Command(t.Context(), r.Clone, "add", "alfa.go")
	r.Write("alfa.go", "package alfa\n\nvar Charlie = 2\n")
	files, e := git.IndexFiles(r.Clone, system.IsGoFile)
	assert.NoError(t, e)
	assert.Any(
		t,
		map[string][]byte{"alfa.go": []byte("package alfa\n\nvar Bravo = 1\n")},
		files,
	)
}

func TestRevisionFilesStayInsideTheirDirectory(t *testing.T) {
	r := repository_tester.New(t)
	r.Write("alfa.go", "package alfa\n")
	r.Write("graft/bravo/bravo.go", "package bravo\n")
	r.Commit(t.Context(), "graft")
	files, e := git.RevisionFiles(
		filepath.Join(r.Clone, "graft", "bravo"),
		constant.HeadReference,
		system.IsGoFile,
	)
	assert.NoError(t, e)
	assert.Any(
		t,
		map[string][]byte{"bravo.go": []byte("package bravo\n")},
		files,
	)
}

func TestRevisionFilesRefuseUnknownRevision(t *testing.T) {
	r := repository_tester.New(t)
	_, e := git.RevisionFiles(r.Clone, "nowhere", system.IsGoFile)
	assert.Error(t, e)
	assert.String(t, "revision not found: nowhere", e.Error())
}
