package whitelist

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model/whitelist_entry"
)

func (s *Service) Entries(x context.Context) ([]*whitelist_entry.Entry, error) {
	return s.store.Entries(x)
}
