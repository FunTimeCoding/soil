package refusal

import (
	"github.com/funtimecoding/soil/pkg/errors/relayed"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"slices"
)

func relay(
	status int,
	e error,
) error {
	if !slices.Contains(constant.GatewayStatuses, status) || !unavailable.Is(e) {
		return e
	}

	return relayed.Wrap(e)
}
