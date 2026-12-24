package web

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/palette"
	"net/http"
)

func (s *Server) paletteMemoriesSearch(
	w http.ResponseWriter,
	q *http.Request,
) {
	query := q.URL.Query().Get("q")
	var items []palette.SearchItem

	if query != "" {
		results, e := s.service.VisibleSearchResults(
			q.Context(),
			PrefixQuery(query),
			10,
			"",
			"",
			constant.AllScope,
		)
		errors.Panic(e)

		for _, m := range results {
			items = append(
				items,
				palette.SearchItem{
					Label:       m.Name,
					Description: m.Description,
					Path:        fmt.Sprintf("/memories/%d", m.Identifier),
					Category:    m.Type,
				},
			)
		}
	}

	fragment := palette.SearchResultList(items)
	w.Header().Set(webConstant.ContentTypeHeader, webConstant.MarkupUnicode)
	errors.Panic(fragment.Render(w))
}
