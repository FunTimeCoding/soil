package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/git/repository_tester"
	"github.com/funtimecoding/soil/pkg/system"
	"os"
	"path/filepath"
	"testing"
)

func TestRevisionFilesRefuseRelativePath(t *testing.T) {
	r := repository_tester.New(t)
	r.Write("alfa.go", "package alfa\n")
	r.Commit(t.Context(), "alfa")
	work, e := os.Getwd()
	assert.NoError(t, e)
	relative, f := filepath.Rel(work, r.Clone)
	assert.NoError(t, f)
	_, g := git.RevisionFiles(relative, constant.HeadReference, system.IsGoFile)
	assert.Error(t, g)
}
