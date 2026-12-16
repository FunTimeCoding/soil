package refusal

import (
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"net/http"
)

func NewDaemonTable() *Table {
	return NewTable().
		Override(http.StatusBadRequest, errorsConstant.ValidationClass).
		Override(http.StatusUnprocessableEntity, errorsConstant.ValidationClass).
		Override(http.StatusForbidden, errorsConstant.ForbiddenClass)
}
