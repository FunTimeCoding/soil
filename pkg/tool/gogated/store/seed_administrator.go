package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (s *Store) SeedAdministrator(
	x context.Context,
	mail string,
	password string,
) error {
	var count int64
	s.database(x).Model(user.Stub()).Count(&count)

	if count > 0 {
		return nil
	}

	hash, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if e != nil {
		return e
	}

	return s.database(x).Create(
		user.New(uuid.New().String(), mail, string(hash)),
	).Error
}
