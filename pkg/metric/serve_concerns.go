package metric

import (
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
)

func (m *Metric) serveConcerns(
	w http.ResponseWriter,
	_ *http.Request,
) {
	web.EncodeNotation(w, m.concerns())
}
