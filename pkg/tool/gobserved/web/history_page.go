package web

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/history_page"
	"net/http"
)

func (s *Server) historyPage(
	w http.ResponseWriter,
	q *http.Request,
) {
	values := q.URL.Query()
	s.view.RenderPage(
		w,
		constant.HistoryTitle,
		constant.HistoryPath,
		history_page.Page(
			history_page.WindowName(values.Get(constant.WindowParameter)),
			values.Get(generativeConstant.ParameterName),
		),
	)
}
