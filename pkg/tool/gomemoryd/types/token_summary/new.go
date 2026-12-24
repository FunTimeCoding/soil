package token_summary

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/token_spread"

func New(
	statistic []*Statistic,
	block *token_spread.Spread,
	description *token_spread.Spread,
	withheld int,
) *Summary {
	return &Summary{
		Statistic:   statistic,
		Block:       block,
		Description: description,
		Withheld:    withheld,
	}
}
