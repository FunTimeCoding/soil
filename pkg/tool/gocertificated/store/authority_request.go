package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
)

func (s *Store) AuthorityRequest(x context.Context, name string) (*authority_request.Request, error) {
	result := authority_request.Stub()

	if e := relational.FetchOne(
		s.database.WithContext(x).Where("name = ?", name),
		result,
		constant.RequestKind,
		name,
	); e != nil {
		return nil, e
	}

	return result, nil
}
