package store

import (
	"context"
	"gorm.io/gorm"
)

func (s *Store) RotateRefreshToken(
	x context.Context,
	requestIdentifier string,
	signature string,
) error {
	return s.database(x).Transaction(
		func(t *gorm.DB) error {
			return rotate(t, requestIdentifier, signature)
		},
	)
}
