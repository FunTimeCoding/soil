package service

import (
	"context"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) homeIdentifier(x context.Context) (string, error) {
	h, e := peer.Guarded(x, s.guard, s.client.Home)

	if e != nil {
		return "", e
	}

	model, _ := h.Dashboard.(map[string]any)
	identifier, _ := model[grafanaConstant.IdentifierKey].(string)

	return identifier, nil
}
