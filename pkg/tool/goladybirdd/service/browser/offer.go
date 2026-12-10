package browser

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/offer"
)

func (s *Service) offer(
	x context.Context,
	identifier string,
) error {
	host, e := s.contextHost(x, identifier)

	if e != nil {
		return e
	}

	entries, f := peer.Guarded(
		x,
		s.credentialGuard,
		func(y context.Context) ([]client.Entry, error) {
			return s.credential.ListHostEntries(y, host)
		},
	)

	if f != nil {
		return f
	}

	s.mutex.Lock()
	s.offers[identifier] = offer.New(host, entries)
	s.mutex.Unlock()
	pairs := []any{}

	for _, v := range entries {
		pairs = append(
			pairs,
			request.NewArray(request.NewText(v.Title), request.NewText(v.User)),
		)
	}

	return s.hand(
		x,
		identifier,
		constant.OffersKind,
		constant.ShownAnswer,
		request.NewArray(pairs...),
		request.NewText(""),
	)
}
