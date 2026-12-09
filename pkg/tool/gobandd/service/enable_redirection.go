package service

import (
	"context"
	bandConstant "github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/constant"
)

func (s *Service) EnableRedirection(
	x context.Context,
	instance string,
) ([]string, error) {
	return guarded(
		context.WithoutCancel(x),
		s,
		instance,
		func(y context.Context, c face.BandClient) ([]string, error) {
			r, e := c.Redirection(y)

			if e != nil {
				return nil, e
			}

			var result []string

			if !r.ListenerEnabled {
				if f := c.EnableListener(y); f != nil {
					return result, f
				}

				result = append(result, constant.ListenerWrite)
			}

			v, g := c.ScreenService(y)

			if g != nil {
				return result, g
			}

			if v.EnabledState != bandConstant.ScreenServiceEnabled &&
				v.EnabledState != bandConstant.ScreenServiceOffline {
				if h := c.EnableScreenService(y); h != nil {
					return result, h
				}

				result = append(result, constant.ScreenServiceWrite)
			}

			return result, nil
		},
	)
}
