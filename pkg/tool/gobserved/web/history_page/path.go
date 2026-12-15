package history_page

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"net/url"
)

func Path(
	base string,
	window string,
	name string,
) string {
	v := url.Values{}

	if name != "" {
		v.Set(generativeConstant.ParameterName, name)
	} else {
		v.Set(constant.WindowParameter, window)
	}

	return join.Empty(base, "?", v.Encode())
}
