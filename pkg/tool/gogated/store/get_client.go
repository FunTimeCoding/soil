package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/store/provider_client"
)

func (s *Store) GetClient(
	x context.Context,
	identifier string,
) (oauth2.Client, error) {
	var row client.Client
	e := s.database(x).Where("identifier = ?", identifier).First(&row).Error

	if e != nil {
		return nil, oauth2.ErrNotFound
	}

	return provider_client.New(&row), nil
}
