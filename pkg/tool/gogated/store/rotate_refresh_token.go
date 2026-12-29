package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"gorm.io/gorm"
)

func (s *Store) RotateRefreshToken(
	x context.Context,
	requestIdentifier string,
	signature string,
) error {
	return relational.WriteSerializable(
		s.database(x),
		func(t *gorm.DB) error {
			return rotate(t, requestIdentifier, signature)
		},
	)
}
