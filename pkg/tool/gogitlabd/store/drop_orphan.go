package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/snapshot"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/subscription_query"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/watched_request"
)

func (s *Store) DropOrphan(x context.Context, k *watched_request.Key) error {
	remaining, e := s.Subscriptions(x, subscription_query.New().Request(k))

	if e != nil || len(remaining) > 0 {
		return e
	}

	return s.database.WithContext(x).
		Where(
			"instance = ? AND project = ? AND request = ?",
			k.Instance,
			k.Project,
			k.Request,
		).
		Delete(snapshot.Stub()).Error
}
