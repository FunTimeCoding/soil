package browser

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/peer"
	"os"
	"path/filepath"
)

func (s *Service) Screenshot(
	x context.Context,
	tab string,
) (string, error) {
	t, e := s.resolveTab(x, tab)

	if e != nil {
		return "", e
	}

	s.navigation.Settle(t)
	image, f := peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]byte, error) {
			return s.client.Screenshot(y, t)
		},
	)

	if f != nil {
		return "", f
	}

	path := filepath.Join(
		s.downloadDirectory,
		fmt.Sprintf("ladybird_%s.png", t),
	)

	if g := os.WriteFile(path, image, 0644); g != nil {
		return "", fmt.Errorf("write file: %w", g)
	}

	return path, nil
}
