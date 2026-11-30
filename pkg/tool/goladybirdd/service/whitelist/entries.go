package whitelist

import "github.com/funtimecoding/soil/pkg/tool/goladybirdd/model/whitelist_entry"

func (s *Service) Entries() ([]*whitelist_entry.Entry, error) {
	return s.store.Entries()
}
