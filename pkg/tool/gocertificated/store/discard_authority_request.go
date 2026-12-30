package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
)

func (s *Store) DiscardAuthorityRequest(x context.Context, name string) error {
	result := s.database.WithContext(x).
		Where("name = ?", name).
		Delete(authority_request.Stub())

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return not_found.New(constant.RequestKind, name)
	}

	return nil
}
