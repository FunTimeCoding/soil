package constant

const (
	ScopeProduction CodeScope = "production"
	ScopeTest       CodeScope = "test"
	ScopeSupport    CodeScope = "support"
	ScopeMock       CodeScope = "mock"
	ScopeExample    CodeScope = "example"
)

const (
	ExampleDirectory     = "example"
	UnitDirectory        = "unit"
	IntegrationDirectory = "integration"
)

const (
	AreaPackage    = "pkg"
	AreaTool       = "tool"
	AreaDepth      = 2
	AreaTallyLimit = 20
)

type CodeScope string
