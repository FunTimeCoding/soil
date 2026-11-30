package store

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model/whitelist_entry"
)

func (s *Store) Remove(domain string) error {
	r := s.mapper.Where(constant.DomainCondition, domain).
		Delete(whitelist_entry.Stub())

	if r.Error != nil {
		return r.Error
	}

	if r.RowsAffected == 0 {
		return not_found.New(constant.WhitelistEntryKind, domain)
	}

	return nil
}
