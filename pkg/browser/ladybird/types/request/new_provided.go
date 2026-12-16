package request

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func NewProvided(request string) *Provided {
	return &Provided{
		Request:      request,
		StatusCode:   http.StatusOK,
		ReasonPhrase: http.StatusText(http.StatusOK),
		Headers: []*Header{
			NewHeader(
				webConstant.ContentTypeHeader,
				constant.LadybirdBlankPageType,
			),
		},
		Body: NewText(constant.LadybirdBlankPage),
	}
}
