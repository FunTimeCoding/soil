package query

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
)

func (s *Service) Explain(
	x context.Context,
	instance string,
	sql string,
	analyze bool,
) (*result.Result, error) {
	prefix := constant.ExplainPrefix

	if analyze {
		prefix = constant.ExplainAnalyzePrefix
	}

	return s.guarded(x, instance, join.Space(prefix, sql))
}
