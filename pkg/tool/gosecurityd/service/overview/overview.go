package overview

import (
	"cmp"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/overview_result"
	"slices"
)

func (s *Service) Overview(x context.Context, show string) (*overview_result.Result, error) {
	flags, e := s.flag.Flags(x, true)

	if e != nil {
		return nil, e
	}

	result := overview_result.New()

	for i := range flags {
		r := s.row(&flags[i])

		if !r.Flag.Mitigated {
			result.Open++

			if r.Flag.Score >= constant.CriticalScore {
				result.Critical++
			}

			switch r.Fix {
			case constant.FixDebian:
				result.DebianFix++
			case constant.FixLocal:
				result.LocalAction++
			}
		}

		if shown(show, r.Flag.Mitigated) {
			result.Rows = append(result.Rows, r)
		}
	}

	slices.SortStableFunc(
		result.Rows,
		func(a *overview_result.Row, b *overview_result.Row) int {
			return cmp.Or(
				cmp.Compare(b.Flag.Score, a.Flag.Score),
				a.Flag.CreateTime.Compare(b.Flag.CreateTime),
			)
		},
	)

	return result, nil
}
