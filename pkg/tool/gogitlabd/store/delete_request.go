package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/snapshot"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/watched_request"
	"gorm.io/gorm"
)

func (s *Store) DeleteRequest(x context.Context, k *watched_request.Key) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			match := "instance = ? AND project = ? AND request = ?"

			if e := t.Where(
				match,
				k.Instance,
				k.Project,
				k.Request,
			).Delete(subscription.Stub()).Error; e != nil {
				return e
			}

			return t.Where(
				match,
				k.Instance,
				k.Project,
				k.Request,
			).Delete(snapshot.Stub()).Error
		},
	)
}
