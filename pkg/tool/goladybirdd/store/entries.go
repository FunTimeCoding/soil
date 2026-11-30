package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model/whitelist_entry"
)

func (s *Store) Entries() ([]*whitelist_entry.Entry, error) {
	result := []*whitelist_entry.Entry{}

	if e := s.mapper.Order(constant.DomainColumn).Find(&result).Error; e != nil {
		return nil, e
	}

	return result, nil
}
