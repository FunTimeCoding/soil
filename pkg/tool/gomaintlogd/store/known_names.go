package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/store"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func (s *Store) KnownNames(x context.Context, entries ...*entry.Entry) (map[string]string, error) {
	var subjects []string

	for _, e := range entries {
		if e.Actor.Kind == webConstant.ActorKindUser {
			subjects = append(subjects, e.Actor.Identifier)
		}
	}

	if len(subjects) == 0 {
		return nil, nil
	}

	return store.New(s.database.WithContext(x)).Names(x, subjects...)
}
