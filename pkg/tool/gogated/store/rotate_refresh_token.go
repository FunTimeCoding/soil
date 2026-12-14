package store

import (
	"context"
	"gorm.io/gorm"
)

func (s *Store) RotateRefreshToken(
	_ context.Context,
	requestIdentifier string,
	signature string,
) error {
	return s.mapper.Transaction(
		func(t *gorm.DB) error {
			return rotate(t, requestIdentifier, signature)
		},
	)
}
