package layout

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"net/http"
)

func PushText(
	w http.ResponseWriter,
	name string,
	text string,
) {
	emit(w, "event: %s\n", name)

	for _, l := range split.NewLine(text) {
		emit(w, "data: %s\n", l)
	}

	emit(w, stringsConstant.Unix)
}
