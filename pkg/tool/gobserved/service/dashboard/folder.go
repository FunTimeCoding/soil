package dashboard

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) folder(x context.Context) (string, error) {
	title := s.settings.Folder

	if title == "" {
		return "", nil
	}

	existing, e := peer.Guarded(x, s.guard, s.client.Folders)

	if e != nil {
		return "", fmt.Errorf("list folders: %w", e)
	}

	for _, f := range existing {
		if f.Title == title {
			return f.UID, nil
		}
	}

	result, f := peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (string, error) {
			return s.client.CreateFolder(y, title)
		},
	)

	if f != nil {
		return "", fmt.Errorf("create folder %s: %w", title, f)
	}

	return result, nil
}
