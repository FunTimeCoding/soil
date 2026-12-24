package token_summary

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"

func (s *Summary) BlockRank(block int) int {
	if len(s.Statistic) == 0 {
		return 0
	}

	lighter := 0

	for _, t := range s.Statistic {
		if t.Block < block {
			lighter++
		}
	}

	return lighter * constant.WholePercent / len(s.Statistic)
}
