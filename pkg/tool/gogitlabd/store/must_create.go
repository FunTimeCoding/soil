package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/subscription"
)

func (s *Store) MustCreate(v *subscription.Subscription) {
	errors.Panic(s.Create(v))
}
