package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/types/service"
)

func (c *Client) unitServices(x context.Context) ([]*service.Service, error) {
	list, e := listing(
		x,
		constant.Systemctl,
		constant.SystemctlList,
		constant.SystemctlServiceType,
		constant.SystemctlAll,
		constant.SystemctlNoLegend,
		constant.SystemctlNoPager,
		constant.SystemctlPlain,
	)

	if e != nil {
		return nil, e
	}

	units := ParseUnits(list)
	path := unitPaths()
	owner := ParseSearch(
		output(
			x,
			constant.DpkgQuery,
			append(
				[]string{constant.DpkgSearch},
				searchPaths(path)...,
			)...,
		),
	)
	names := make(map[string]string)

	for unit, p := range path {
		names[unit] = Owner(owner, p)
	}

	policies := ParsePolicy(
		output(
			x,
			constant.AptCache,
			append(
				[]string{constant.AptCachePolicy},
				values(names)...,
			)...,
		),
	)
	manual := ParseManual(output(x, constant.AptMark, constant.AptMarkManual))
	var result []*service.Service

	for unit, state := range units {
		result = append(
			result,
			service.NewUnit(
				unit,
				state,
				path[unit],
				names[unit],
				policies,
				manual,
			),
		)
	}

	return result, nil
}
