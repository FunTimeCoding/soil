package service

import (
	"context"
	nutConstant "github.com/funtimecoding/soil/pkg/nut/constant"
	"github.com/funtimecoding/soil/pkg/nut/detached"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/types/reading"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/types/target"
)

func readTarget(
	x context.Context,
	t *target.Target,
) ([]*reading.Reading, error) {
	return peer.Guarded(
		x,
		t.Guard,
		func(y context.Context) ([]*reading.Reading, error) {
			batteries, e := t.Client.Batteries(y)

			if e != nil {
				return nil, e
			}

			var result []*reading.Reading

			for _, b := range batteries {
				v, f := t.Client.Variables(y, b)

				if detached.Is(f) {
					result = append(
						result,
						reading.NewDetached(
							t.Server,
							b,
							detached.Code(f) != nutConstant.DriverNotConnected,
						),
					)

					continue
				}

				if f != nil {
					return nil, f
				}

				result = append(result, reading.New(t.Server, b, v))
			}

			return result, nil
		},
	)
}
