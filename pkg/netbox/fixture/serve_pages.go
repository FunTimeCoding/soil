package fixture

import (
	"encoding/json"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"net/http"
	"strconv"
)

func servePages(
	names []string,
	failure *int,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		q *http.Request,
	) {
		w.Header().Set("Content-Type", "application/json")
		offset := 0

		if v := q.URL.Query().Get("offset"); v != "" {
			parsed, e := strconv.Atoi(v)
			errors.PanicOnError(e)
			offset = parsed
		}

		if failure != nil && offset == *failure {
			w.WriteHeader(http.StatusInternalServerError)

			return
		}

		var next any

		if offset+1 < len(names) {
			next = fmt.Sprintf(constant.FixturePagedNextFormat, offset+1)
		}

		results := []map[string]any{}

		if offset < len(names) {
			n := names[offset]
			results = append(
				results,
				map[string]any{
					"id":      offset + 1,
					"url":     constant.FixturePagedRowLocator,
					"display": n,
					"name":    n,
					"slug":    n,
					"_depth":  0,
				},
			)
		}

		b, e := json.Marshal(
			map[string]any{
				"count":    len(names),
				"next":     next,
				"previous": nil,
				"results":  results,
			},
		)
		errors.PanicOnError(e)
		respond(w, string(b))
	}
}
