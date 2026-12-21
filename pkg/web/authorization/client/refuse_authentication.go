package client

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (c *Client) refuseAuthentication(
	w http.ResponseWriter,
	e error,
) {
	if c.reporter != nil {
		c.reporter.CaptureException(e)
	}

	http.Error(
		w,
		classify.Message(e, constant.AuthenticationRecordFailed),
		http.StatusInternalServerError,
	)
}
