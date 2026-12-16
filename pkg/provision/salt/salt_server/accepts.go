package salt_server

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"io"
	"net/http"
	"strings"
)

func accepts(r *http.Request) bool {
	b, e := io.ReadAll(r.Body)

	return e == nil && strings.Contains(string(b), constant.SaltKeyAccept)
}
