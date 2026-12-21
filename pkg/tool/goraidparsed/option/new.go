package option

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/external/top_stats_program"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/face"
)

func New() *Parser {
	return &Parser{
		TopStats: func(path string) face.TopStatsParser {
			return top_stats_program.New(path)
		},
	}
}
