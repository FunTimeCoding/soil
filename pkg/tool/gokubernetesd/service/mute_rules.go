package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store/mute_rule"
)

func (s *Service) MuteRules(x context.Context) ([]mute_rule.MuteRule, error) {
	return s.store.MuteRules(x)
}
