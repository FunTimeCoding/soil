package backup

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/peered"
)

func (s *Service) restored(
	x context.Context,
	i *instance.Instance,
	p *peered.Peered,
	database string,
	path string,
	clean bool,
) error {
	return p.Guard().Write(
		x,
		func(y context.Context) error {
			z, cancel := context.WithTimeout(y, constant.RestoreTimeout)
			defer cancel()

			return s.dump.Restore(z, i, database, path, clean)
		},
	)
}
