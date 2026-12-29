package web

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"net/http"
	"strconv"
)

func raidIdentifier(r *http.Request) (uint, error) {
	text := r.PathValue(constant.IdentifierParameter)
	result, e := strconv.ParseUint(text, 10, 32)

	if e != nil {
		return 0, not_found.New("raid", text)
	}

	return uint(result), nil
}
