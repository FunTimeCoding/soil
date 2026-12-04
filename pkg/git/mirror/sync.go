package mirror

import (
	"context"
	"errors"
	"github.com/go-git/go-git/v5"
)

func (m *Mirror) Sync(x context.Context) error {
	if m.locator == "" {
		return nil
	}

	r, e := git.PlainOpen(m.directory)

	if errors.Is(e, git.ErrRepositoryNotExists) {
		return m.clone(x)
	}

	if e != nil {
		return e
	}

	if f := m.verify(r); f != nil {
		return f
	}

	return m.update(x, r)
}
