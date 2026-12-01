package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"testing"
)

func (s *Server) VerifyBase(t *testing.T) {
	t.Helper()
	s.VerifyStatus(t, webConstant.HealthPath, http.StatusOK)
	s.VerifyStatus(t, webConstant.VersionPath, http.StatusOK)
	s.VerifyStatus(t, webConstant.ReachablePath, http.StatusUnauthorized)
	r := s.exchange(t, s.Requester(t), s.Target(webConstant.ReachablePath))
	defer errors.PanicClose(r.Body)
	assert.Integer(t, http.StatusNoContent, r.StatusCode)
}
