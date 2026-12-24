package token_summary

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/token_spread"

type Summary struct {
	Statistic   []*Statistic         `json:"statistic"`
	Block       *token_spread.Spread `json:"block"`
	Description *token_spread.Spread `json:"description"`
	Withheld    int                  `json:"withheld"`
}
