package browser

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/page_request"
)

func (s *Service) fillLogin(
	x context.Context,
	identifier string,
	r *page_request.Request,
) error {
	if !r.Trusted {
		return validation.New("offer picked without a trusted click")
	}

	s.mutex.Lock()
	o := s.offers[identifier]
	s.mutex.Unlock()

	if o == nil || r.Offer < 0 || r.Offer >= len(o.Entries) {
		return not_found.New("offer", r.Offer)
	}

	host, e := s.contextHost(x, identifier)

	if e != nil {
		return e
	}

	if host != o.Host {
		return validation.New("page left %s since the offers", o.Host)
	}

	entry := o.Entries[r.Offer]
	password, f := peer.Guarded(
		x,
		s.credentialGuard,
		func(y context.Context) (string, error) {
			return s.credential.GetEntryPassword(y, entry.Identifier)
		},
	)

	if f != nil {
		return f
	}

	return s.hand(
		x,
		identifier,
		constant.FillKind,
		constant.FilledAnswer,
		request.NewText(entry.User),
		request.NewText(password),
	)
}
