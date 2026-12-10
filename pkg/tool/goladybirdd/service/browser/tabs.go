package browser

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Tabs(x context.Context) ([]*response.Context, error) {
	return peer.Guarded(x, s.guard, s.client.Tree)
}
