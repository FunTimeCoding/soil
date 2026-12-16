package server

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func challenge(
	w http.ResponseWriter,
	status int,
	code string,
) {
	v := constant.BearerScheme

	if code != "" {
		v = fmt.Sprintf("%s error=%q", constant.BearerScheme, code)
	}

	w.Header().Set(webConstant.ChallengeHeader, v)
	w.WriteHeader(status)
}
