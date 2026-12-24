package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Store) Decide(
	x context.Context,
	identifier uint,
	kind constant.InputKind,
	channel constant.InputChannel,
	value string,
) error {
	return recordInput(
		s.database.WithContext(x),
		identifier,
		kind,
		channel,
		value,
		s.clock(),
	)
}
