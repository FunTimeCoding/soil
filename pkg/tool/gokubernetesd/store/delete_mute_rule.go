package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store/mute_rule"
)

func (s *Store) DeleteMuteRule(x context.Context, identifier uint) error {
	return s.database.WithContext(x).Delete(mute_rule.Stub(), identifier).Error
}
