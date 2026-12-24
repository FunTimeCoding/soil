package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/store/provider_client"
	"gorm.io/gorm"
)

func (s *Store) getClientInternal(x context.Context, identifier string) (oauth2.Client, error) {
	var row client.Client
	e := s.database(x).Where("identifier = ?", identifier).First(&row).Error

	if e != nil {
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil, oauth2.ErrNotFound
		}

		return nil, e
	}

	return provider_client.New(&row), nil
}
