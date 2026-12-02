package backup

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func (s *Service) refuseHeld(
	x context.Context,
	store string,
) error {
	held, e := s.holders.Holding(
		x,
		store,
		join.Empty(store, constant.WalSuffix),
		join.Empty(store, constant.SharedMemorySuffix),
	)

	if e != nil {
		return e
	}

	if len(held) == 0 {
		return nil
	}

	var described []string

	for _, h := range held {
		described = append(
			described,
			fmt.Sprintf(constant.HolderDescription, h.Process, h.Command),
		)
	}

	return conflict.Format(constant.HoldersRefused, join.CommaSpace(described))
}
