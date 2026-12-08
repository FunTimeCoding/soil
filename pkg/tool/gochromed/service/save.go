package service

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/saved"
)

func (s *Service) save(
	t *tab.Tab,
	extension string,
	content []byte,
) (*saved.Saved, error) {
	return s.write(
		t,
		fmt.Sprintf("chrome_%s.%s", t.Identifier, extension),
		content,
	)
}
