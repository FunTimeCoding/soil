package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store/mute_rule"
)

func (s *Store) MuteRules(x context.Context) ([]mute_rule.MuteRule, error) {
	var result []mute_rule.MuteRule

	return result, s.database.WithContext(x).Order(constant.CreateTimeColumn).Find(
		&result,
	).Error
}
