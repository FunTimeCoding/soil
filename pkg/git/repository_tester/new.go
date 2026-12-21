package repository_tester

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"path/filepath"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	root := t.TempDir()
	upstream := filepath.Join(root, "upstream.git")
	result := &Tester{Clone: filepath.Join(root, constant.Clone)}
	Command(
		t.Context(),
		root,
		constant.Init,
		"--bare",
		"--initial-branch=main",
		upstream,
	)
	Command(t.Context(), root, constant.Clone, upstream, result.Clone)
	Command(
		t.Context(),
		result.Clone,
		constant.Configuration,
		"user.email",
		"test@example.com",
	)
	Command(
		t.Context(),
		result.Clone,
		constant.Configuration,
		"user.name",
		"Test",
	)
	Command(
		t.Context(),
		result.Clone,
		constant.Configuration,
		constant.HooksPathKey,
		".git/hooks",
	)
	result.Write(soil.ReadmeFile, "# base\n")
	result.Commit(t.Context(), "base")
	Command(
		t.Context(),
		result.Clone,
		constant.Push,
		constant.SetUpstreamArgument,
		constant.OriginRemote,
		constant.MainBranch,
	)

	return result
}
