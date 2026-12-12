package constant

const (
	FixtureAlfaRoot            = "alfa"
	FixtureBravoRoot           = "bravo"
	FixtureAlfaInstance        = "alfa"
	FixtureBravoInstance       = "bravo"
	FixtureFrontendNewSample   = "package web\n\nimport \"github.com/funtimecoding/soil/pkg/web/layout\"\n\nfunc New() *Server {\n\treturn &Server{view: view.New(layout.New(constant.Identity, theme.Straw, favicon).WithStyle(constant.Style).WithItems(a, b))}\n}\n"
	FixtureFrontendPlainSample = "package web\n\nimport \"github.com/funtimecoding/soil/pkg/web/layout\"\n\nfunc New() *Server {\n\treturn &Server{view: view.New(layout.New(constant.Identity, \"\", nil))}\n}\n"
	FixtureFrontendSignOnMount = "package web\n\nfunc (s *Server) Mount(g *guard.Mux) {\n\ts.authorization.Mount(g)\n}\n"
	FixtureFrontendMountSample = "package web\n\nfunc (s *Server) Mount(g *guard.Mux) {\n\ts.authorization.Mount(g)\n\ts.view.Mount(g)\n}\n"
	FixtureClosedRun           = "package gotestd\n\nfunc Run() {\n\td := daemon.New()\n\tdefer d.Close()\n\tlifecycle.New()\n}\n"
	FixtureUnclosedRun         = "package gotestd\n\nfunc Run() {\n\td := daemon.New()\n\tlifecycle.New()\n}\n"
	FixtureClockRun            = "package gotestd\n\nfunc Run() {\n\td := daemon.New()\n\tdefer d.Close()\n\tlifecycle.New().WithWorker(worker.New())\n}\n"
	FixtureClientRun           = "package gotestd\n\nfunc Run() {\n\tc := alfa.NewClient()\n\td := daemon.New(c)\n\tdefer d.Close()\n\tlifecycle.New()\n}\n"
	FixtureLocalOpenRun        = "package gotestd\n\nfunc Run(o *option.Option) {\n\td := daemon.New()\n\tdefer d.Close()\n\tc := lifecycle.New()\n\tc.NewServer()\n\to.OpenStore()\n\tserver.New(func(g *guard.Mux) {\n\t\tg.OpenMount(\"/\")\n\t})\n}\n"
	FixtureMeteredRun          = "package gotestd\n\nfunc Run() {\n\tm := metric.New()\n\td := daemon.New(m.Registry())\n\tdefer d.Close()\n\tlifecycle.New().WithWorkers(d.Workers()...)\n}\n"
	FixtureMeasuredRun         = "package gotestd\n\nfunc Run() {\n\tm := metric.New()\n\td := daemon.New(m.Registry())\n\tdefer d.Close()\n\tm.Peers(d.Workers())\n\tlifecycle.New().WithWorkers(d.Workers()...)\n}\n"
	FixtureMapperService       = "package book\n\nimport \"gorm.io/gorm\"\n\ntype Service struct{ mapper *gorm.DB }\n"
)
