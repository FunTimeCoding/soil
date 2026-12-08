package constant

const (
	NilAssertionKey   = "nil_assertion"
	AssertPackagePath = "github.com/funtimecoding/soil/pkg/assert"
)

const (
	AssertTrue         = "assert.True"
	AssertNil          = "assert.Nil"
	AssertNotNil       = "assert.NotNil"
	AssertFatalOnError = "assert.FatalOnError"
	AssertError        = "assert.Error"
)

const (
	NilComparisonFormat  = "%s compares with nil by hand - use %s"
	ErrorNilFormat       = "%s checks an error with a nil helper - use %s"
	ConcreteErrorFormat  = "%s takes %s, whose nil pointer is not a nil error - use %s"
	ReadAfterCheckFormat = "%s keeps going when it fails, and line %d reads %s - use assert.FatalNotNil"
)
