package label

import (
	"context"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (s *Service) GetLabel(
	x context.Context,
	sessionIdentifier string,
	key string,
) (string, error) {
	values, e := s.store.GetLabel(x, sessionIdentifier, key)

	return join.Comma(values), e
}
