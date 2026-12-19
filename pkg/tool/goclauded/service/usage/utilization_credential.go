package usage

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/utilization/credential"
)

func (s *Service) UtilizationCredential(
	x context.Context,
) *credential.Credential {
	if s.utilization == nil {
		return nil
	}

	return s.credential(x)
}
