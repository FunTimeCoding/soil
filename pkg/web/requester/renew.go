package requester

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/face"
	"net/http"
)

func (r *Requester) renew(
	q *http.Request,
	response *http.Response,
) (bool, error) {
	if q.URL.Host != r.ownHost() {
		return false, nil
	}

	if c, okay := r.authorizer.(face.Challenged); okay {
		challenge := response.Header.Get(constant.Authenticate)

		if challenge == "" {
			return false, nil
		}

		return true, c.Answer(challenge)
	}

	if n, okay := r.authorizer.(face.Renewable); okay {
		return true, n.Renew()
	}

	return false, nil
}
