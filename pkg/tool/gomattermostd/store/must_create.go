package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
)

func (s *Store) MustCreate(x context.Context, v *subscription.Subscription) {
	errors.Panic(s.Create(x, v))
}
