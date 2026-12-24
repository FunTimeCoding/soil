package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"net/url"
	"strings"
)

func (s *Service) PostLogoutLocator(
	x context.Context,
	clientIdentifier string,
	locator string,
) (string, error) {
	if clientIdentifier == "" || locator == "" {
		return "", nil
	}

	back, e := url.Parse(locator)

	if e != nil {
		return "", nil
	}

	row, f := s.store.ClientRow(x, clientIdentifier)

	if not_found.Is(f) {
		return "", nil
	}

	if f != nil {
		return "", f
	}

	for registered := range strings.SplitSeq(row.RedirectLocators, "\n") {
		u, g := url.Parse(registered)

		if g == nil && u.Scheme == back.Scheme && u.Host == back.Host {
			return locator, nil
		}
	}

	return "", nil
}
