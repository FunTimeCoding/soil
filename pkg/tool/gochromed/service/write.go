package service

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/saved"
	"net/http"
	"os"
	"path/filepath"
)

func (s *Service) write(
	t *tab.Tab,
	name string,
	content []byte,
) (*saved.Saved, error) {
	path := filepath.Join(s.downloadDirectory, name)

	if e := os.WriteFile(path, content, 0644); e != nil {
		return nil, fmt.Errorf("write file: %w", e)
	}

	return saved.New(
		path,
		t.Title,
		len(content),
		http.DetectContentType(content),
	), nil
}
