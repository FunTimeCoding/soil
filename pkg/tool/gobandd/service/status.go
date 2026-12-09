package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/status"
)

func (s *Service) Status(
	x context.Context,
	instance string,
) (*status.Status, error) {
	return guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.BandClient) (*status.Status, error) {
			result := status.New(instance)

			for _, read := range []func(
				context.Context,
				face.BandClient,
				*status.Status,
			) error{
				readHost,
				readSetup,
				readScreen,
				readRedirection,
				readScreenService,
				readConsent,
				readPower,
			} {
				if e := read(y, c, result); e != nil {
					return nil, e
				}
			}

			return result, nil
		},
	)
}
