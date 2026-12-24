package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store/mute_rule"
)

func (s *Store) CreateMuteRule(
	x context.Context,
	reason string,
	message string,
	cluster string,
) error {
	return s.database.WithContext(x).Create(
		mute_rule.New(reason, message, cluster),
	).Error
}
