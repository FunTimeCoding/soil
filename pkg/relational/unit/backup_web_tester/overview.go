package backup_web_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/relational/backup_web"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/unit/backup_service_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/route"
	"github.com/funtimecoding/soil/pkg/web/unit/view_tester"
	"net/http"
	"net/http/httptest"
	"testing"
)

func Overview(
	t *testing.T,
	s *backup_service_tester.Service,
	r *memory.Memory,
) string {
	t.Helper()
	handlers := map[string]http.HandlerFunc{}
	backup_web.New(s, view_tester.New(), r).Mount(
		func(pattern string, h http.HandlerFunc) { handlers[pattern] = h },
	)
	w := httptest.NewRecorder()
	handlers[route.Get(constant.BackupsPattern)](
		w,
		httptest.NewRequest(http.MethodGet, webConstant.RootPath, nil),
	)
	assert.Integer(t, http.StatusOK, w.Code)

	return w.Body.String()
}
