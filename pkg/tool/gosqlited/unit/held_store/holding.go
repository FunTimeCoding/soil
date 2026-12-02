package held_store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/holder"
)

func (s *Store) Holding(
	_ context.Context,
	paths ...string,
) ([]*holder.Holder, error) {
	s.Asked = append(s.Asked, paths)

	return s.Holders, nil
}
