package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lifecycle/constant"
	"github.com/funtimecoding/soil/pkg/stamp"
	"github.com/funtimecoding/soil/pkg/stamp/report"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/route"
	"github.com/funtimecoding/soil/pkg/web/stopping"
	"net"
	"net/http"
	"net/http/pprof"
	"slices"
)

func (s *Server) Start(x context.Context) {
	s.Setup(s.Mux)
	s.Mux.HandleFunc(
		route.Get(webConstant.HealthPath),
		func(
			w http.ResponseWriter,
			_ *http.Request,
		) {
			w.WriteHeader(http.StatusOK)
		},
	)
	s.Mux.HandleFunc(
		route.Get(webConstant.VersionPath),
		func(
			w http.ResponseWriter,
			_ *http.Request,
		) {
			web.EncodeNotation(w, report.New(s.identity.Name(), stamp.New()))
		},
	)

	if s.profiling {
		s.Mux.HandleFunc("GET /debug/pprof/", pprof.Index)
		s.Mux.HandleFunc("GET /debug/pprof/cmdline", pprof.Cmdline)
		s.Mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
		s.Mux.HandleFunc("GET /debug/pprof/symbol", pprof.Symbol)
		s.Mux.HandleFunc("GET /debug/pprof/trace", pprof.Trace)
	}

	var m http.Handler = s.Mux

	for _, wrap := range slices.Backward(s.middleware) {
		m = wrap(m)
	}

	s.stopping = make(chan struct{})
	s.http = web.Server(
		web.TraceMiddleware(stopping.Middleware(s.stopping)(m)),
		s.Address,
	)
	s.http.RegisterOnShutdown(s.stop)
	s.started = x
	s.http.BaseContext = func(net.Listener) context.Context {
		return context.WithoutCancel(x)
	}

	if s.headerTimeout > 0 {
		s.http.ReadHeaderTimeout = s.headerTimeout
	}

	if s.protected {
		s.http.ReadTimeout = constant.ReadWriteTimeout
		s.http.WriteTimeout = constant.ReadWriteTimeout

		if s.writeTimeout > 0 {
			s.http.WriteTimeout = s.writeTimeout
		}
	}

	if s.certificate != "" {
		web.ServeCertificateAsynchronous(s.http, s.certificate, s.key)
	} else if s.listener != nil {
		web.ServeListenerAsynchronous(s.http, s.listener)
	} else {
		web.ServeAsynchronous(s.http)
	}
}
