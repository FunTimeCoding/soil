package error_issue

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/error_report"
	"strings"
	"time"
)

func New(
	r *error_report.Report,
	at time.Time,
) *Issue {
	return &Issue{
		GroupKey:  r.GroupKey(),
		Title:     strings.ReplaceAll(r.Title(), "\x00", ""),
		Level:     r.Level,
		Service:   r.Service,
		Count:     1,
		FirstTime: at,
		LastTime:  at,
		Report:    r,
	}
}
