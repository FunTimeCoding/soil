package audience_strategy

import (
	"context"
	"github.com/ory/fosite"
)

func (s *Strategy) GenerateAccessToken(
	x context.Context,
	q fosite.Requester,
) (string, string, error) {
	return s.CoreStrategy.GenerateAccessToken(x, namedAudience(q))
}
