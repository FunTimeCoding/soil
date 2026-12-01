package web

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"net/http"
)

func pathIdentifier(
	q *http.Request,
	name string,
) (snowflake.ID, error) {
	value := q.PathValue(name)
	result, e := snowflake.Parse(value)

	if e != nil || result == 0 {
		return 0, not_found.New(name, value)
	}

	return result, nil
}
