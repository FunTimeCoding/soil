package mirror

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func resolve(
	r *git.Repository,
	commit string,
) (*object.Commit, error) {
	hash, e := r.ResolveRevision(plumbing.Revision(commit))

	if errors.Is(e, plumbing.ErrReferenceNotFound) ||
		errors.Is(e, plumbing.ErrObjectNotFound) {
		return nil, not_found.New(constant.CommitKind, commit)
	}

	if e != nil {
		return nil, e
	}

	return r.CommitObject(*hash)
}
