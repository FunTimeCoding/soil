package browser

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/peer"
	"net/url"
	"strings"
)

func (s *Service) contextHost(
	x context.Context,
	identifier string,
) (string, error) {
	contexts, e := peer.Guarded(x, s.guard, s.client.Tree)

	if e != nil {
		return "", e
	}

	for len(contexts) > 0 {
		c := contexts[0]
		contexts = append(contexts[1:], c.Children...)

		if c.Identifier != identifier {
			continue
		}

		l, f := url.Parse(c.Locator)

		if f != nil {
			return "", f
		}

		return strings.ToLower(l.Hostname()), nil
	}

	return "", not_found.New("tab", identifier)
}
