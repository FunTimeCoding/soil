package traffic_writer

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"strings"
)

func (w *Writer) events() bool {
	return w.request.Method == http.MethodGet &&
		w.status == http.StatusOK &&
		strings.HasPrefix(
			w.Header().Get(webConstant.ContentTypeHeader),
			webConstant.EventStream,
		)
}
