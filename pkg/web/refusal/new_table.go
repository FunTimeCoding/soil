package refusal

import (
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func NewTable() *Table {
	rows := map[int]string{
		http.StatusNotFound:           errorsConstant.NotFoundClass,
		http.StatusConflict:           errorsConstant.ConflictClass,
		http.StatusTooManyRequests:    errorsConstant.UnavailableClass,
		http.StatusBadGateway:         errorsConstant.UnavailableClass,
		http.StatusServiceUnavailable: errorsConstant.UnavailableClass,
		http.StatusGatewayTimeout:     errorsConstant.UnavailableClass,
	}

	for _, status := range constant.CloudflareOriginStatuses {
		rows[status] = errorsConstant.UnavailableClass
	}

	return &Table{rows: rows}
}
