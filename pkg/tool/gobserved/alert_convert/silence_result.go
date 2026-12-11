package alert_convert

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/paginate"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func SilenceResult(
	v []*silence.Silence,
	limit int,
	offset int,
) *server.SilenceResult {
	return &server.SilenceResult{
		Silences: paginate.Slice(Silences(v), limit, offset),
		Total:    len(v),
	}
}
