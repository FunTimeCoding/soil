package backup_web

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"net/http"
)

func (s *Server) remove(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	instance := r.FormValue(constant.InstanceField)
	name := r.FormValue(constant.BackupField)
	s.answerAction(
		w,
		r,
		instance,
		s.backups.Delete(instance, name),
		fmt.Sprintf(constant.BackupRemoved, name, instance),
	)
}
