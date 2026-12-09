package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"io"
	"net/http"
)

func (o *Tester) PasskeysPage(page *http.Cookie) (int, string) {
	o.t.Helper()
	response := o.Exchange(o.Target(constant.PasskeysPath).WithCookie(page))
	defer errors.PanicClose(response.Body)
	body, e := io.ReadAll(response.Body)
	assert.FatalOnError(o.t, e)

	return response.StatusCode, string(body)
}
