package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
)

func (s *Store) AuthorityRequests(x context.Context) ([]authority_request.Request, error) {
	var result []authority_request.Request

	return result, s.database.WithContext(x).
		Order("requested_at").
		Find(&result).Error
}
