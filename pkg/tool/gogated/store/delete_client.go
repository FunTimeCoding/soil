package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
)

func (s *Store) DeleteClient(x context.Context, identifier string) error {
	return s.database(x).Where(
		"identifier = ?",
		identifier,
	).Delete(client.Stub()).Error
}
