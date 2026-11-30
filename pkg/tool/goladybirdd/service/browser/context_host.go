package browser

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"net/url"
	"strings"
)

func (s *Service) contextHost(identifier string) (string, error) {
	contexts, e := guarded(s, s.client.Tree)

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
