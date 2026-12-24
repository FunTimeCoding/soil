package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model/whitelist_entry"
)

func (s *Store) Add(x context.Context, domain string) error {
	found, e := relational.FindOne(
		s.mapper.WithContext(x).Where(constant.DomainCondition, domain),
		whitelist_entry.Stub(),
	)

	if e != nil {
		return e
	}

	if found {
		return conflict.Exists(constant.WhitelistEntryKind, domain)
	}

	v := whitelist_entry.Stub()
	v.Domain = domain

	return s.mapper.WithContext(x).Create(v).Error
}
