package outage_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/getkin/kin-openapi/openapi3"
	"net/http"
)

func (o *Tester) status(
	s *model_context_server.Server,
	path string,
	method string,
	operation *openapi3.Operation,
	parameters map[string]string,
	bodies map[string]string,
) (int, error) {
	o.t.Helper()
	q := s.Target(
		join.Empty(fillPath(path, parameters), query(operation, parameters)),
	).
		WithMethod(method).
		WithHeader(constant.ContentTypeHeader, constant.Object).
		WithContext(o.t.Context())

	if method != http.MethodGet && method != http.MethodDelete {
		v, okay := bodies[operation.OperationID]

		if !okay {
			v = body(operation)
		}

		q.WithBody(constant.Object, []byte(v))
	}

	r, e := s.Requester(o.t).Exchange(q)

	if e != nil {
		return 0, e
	}

	errors.PanicClose(r.Body)

	return r.StatusCode, nil
}
