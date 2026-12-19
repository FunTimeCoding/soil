package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/metric_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/rule_query"
)

func (s *Server) GetRules(
	x context.Context,
	r server.GetRulesRequestObject,
) (server.GetRulesResponseObject, error) {
	p := r.Params
	instance, e := s.resolve(p.Instance, constant.PrometheusPeer, hasPrometheus)

	if e != nil {
		return s.getRulesRefused(x, e), nil
	}

	v, e := s.metric.SelectRules(
		x,
		instance,
		rule_query.New(text(p.Type), text(p.Name), text(p.Group), text(p.State)),
	)

	if e != nil {
		return s.getRulesRefused(x, e), nil
	}

	return server.GetRules200JSONResponse(
		*metric_convert.RuleResult(v, number(p.Limit), number(p.Offset)),
	), nil
}
