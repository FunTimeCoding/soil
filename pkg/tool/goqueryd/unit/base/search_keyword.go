package base

import "github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"

func (s *Server) SearchKeyword(
	query string,
	metadata map[string]string,
) string {
	arguments := map[string]any{
		"query":       query,
		constant.Mode: constant.KeywordMode,
	}

	if len(metadata) > 0 {
		arguments[constant.Metadata] = metadata
	}

	return s.Tools().MustCallTool(constant.Search, arguments)
}
