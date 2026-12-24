package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/store/claim"
)

func (s *Service) ClaimItem(
	x context.Context,
	item string,
	owner string,
) (*claim.Claim, error) {
	if e := validateClaim(item, owner); e != nil {
		return nil, e
	}

	return s.store.ClaimItem(x, item, owner)
}
