package web

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (s *Server) delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	instance, e := s.queryInstance(r)

	if e != nil {
		http.Error(w, e.Error(), http.StatusBadRequest)

		return
	}

	project := queryInteger(r, argumentConstant.Project)
	pipeline := queryInteger(r, argumentConstant.Pipeline)
	x := r.Context()
	errors.PanicOnError(
		s.service.DeletePipeline(x, instance, project, pipeline),
	)

	for _, f := range s.service.Refresh(x) {
		if classify.Reportable(f) {
			s.reporter.CaptureException(f)
		}
	}

	w.Header().Set(webConstant.ExtendedRedirectHeader, constant.BoardPath)
}
