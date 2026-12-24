package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model/whitelist_entry"
)

func (s *Store) Entries(x context.Context) ([]*whitelist_entry.Entry, error) {
	result := []*whitelist_entry.Entry{}

	if e := s.mapper.WithContext(x).Order(constant.DomainColumn).Find(&result).Error; e != nil {
		return nil, e
	}

	return result, nil
}
