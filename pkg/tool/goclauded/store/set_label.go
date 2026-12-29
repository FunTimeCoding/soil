package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/label"
	"gorm.io/gorm"
)

func (s *Store) SetLabel(
	x context.Context,
	sessionIdentifier string,
	key string,
	values []string,
) ([]string, error) {
	var old []string

	if e := relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			current, f := labelValues(t, sessionIdentifier, key)

			if f != nil {
				return f
			}

			old = current

			if g := t.Where(
				"session_identifier = ? AND key = ?",
				sessionIdentifier,
				key,
			).Delete(label.Stub()).Error; g != nil {
				return g
			}

			for _, v := range values {
				if h := t.Create(
					label.New(sessionIdentifier, key, v),
				).Error; h != nil {
					return h
				}
			}

			return nil
		},
	); e != nil {
		return nil, e
	}

	return old, nil
}
