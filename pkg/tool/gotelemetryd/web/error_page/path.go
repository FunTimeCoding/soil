package error_page

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"net/url"
	"strconv"
)

func path(identifier uint) string {
	q := url.Values{}
	q.Set(
		generativeConstant.ParameterIdentifier,
		strconv.FormatUint(uint64(identifier), 10),
	)

	return (&url.URL{Path: constant.ErrorPath, RawQuery: q.Encode()}).String()
}
