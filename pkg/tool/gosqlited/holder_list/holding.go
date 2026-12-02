package holder_list

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/run"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/holder"
	"slices"
)

func (l *List) Holding(
	x context.Context,
	paths ...string,
) ([]*holder.Holder, error) {
	r := run.New().NoPanic().WithContext(x)
	output := r.Start(
		slices.Concat(
			l.program,
			[]string{constant.HolderFields, constant.HolderPathSeparator},
			paths,
		)...,
	)

	if r.Exit == constant.HolderNoneExit && output == "" {
		return []*holder.Holder{}, nil
	}

	if r.Error != nil {
		return nil, fmt.Errorf("list holders: %w: %s", r.Error, r.ErrorString)
	}

	return parse(output, l.own), nil
}
