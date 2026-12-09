package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/ory/fosite"
	"slices"
)

func (s *Service) CheckAudience(q fosite.AccessRequester) error {
	if !q.GetGrantTypes().ExactOne(constant.GrantRefreshToken) {
		return nil
	}

	listed := q.GetClient().GetAudience()

	for _, audience := range fosite.GetAudiences(q.GetRequestForm()) {
		if !slices.Contains(listed, audience) {
			return fosite.ErrInvalidRequest.WithHintf(
				constant.AudienceNotListed,
				audience,
			)
		}
	}

	return nil
}
