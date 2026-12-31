package webhook

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"net/http"
)

func (s *Server) refuse(
	w http.ResponseWriter,
	status int,
	e error,
) {
	s.metric.CountFailure()
	s.logger.Structured(constant.ReportFailText, constant.LogError, e.Error())
	http.Error(w, http.StatusText(status), status)
}
