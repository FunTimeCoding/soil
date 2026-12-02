package backup_web

import (
	"fmt"
	"github.com/dustin/go-humanize"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"net/http"
)

func (s *Server) create(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	instance := r.FormValue(constant.InstanceField)
	b, e := s.backups.Create(r.Context(), instance)
	var success string

	if e == nil {
		success = fmt.Sprintf(
			constant.BackupCreated,
			instance,
			b.Name,
			humanize.Bytes(uint64(b.Size)),
		)
	}

	s.answerAction(w, r, instance, e, success)
}
