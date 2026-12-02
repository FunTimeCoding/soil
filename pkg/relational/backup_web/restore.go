package backup_web

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"net/http"
)

func (s *Server) restore(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	instance := r.FormValue(constant.InstanceField)
	name := r.FormValue(constant.BackupField)
	into, e := s.backups.Restore(
		r.Context(),
		instance,
		name,
		r.FormValue(constant.TargetField),
	)
	s.answerAction(
		w,
		r,
		instance,
		e,
		fmt.Sprintf(constant.BackupRestored, instance, name, into),
	)
}
