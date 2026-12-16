package flow_tester

import (
	"encoding/json"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (o *Tester) UserDetail(token string) (int, string, map[string]any) {
	o.t.Helper()
	q := o.Target(constant.UserDetailPath)

	if token != "" {
		q.WithHeader(
			webConstant.AuthorizationHeader,
			fmt.Sprintf("%s %s", constant.BearerScheme, token),
		)
	}

	r := o.Exchange(q)
	defer errors.PanicClose(r.Body)
	challenge := r.Header.Get(webConstant.ChallengeHeader)

	if r.StatusCode != http.StatusOK {
		return r.StatusCode, challenge, nil
	}

	var result map[string]any
	assert.FatalOnError(o.t, json.NewDecoder(r.Body).Decode(&result))

	return r.StatusCode, challenge, result
}
