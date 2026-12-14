package face

import "github.com/funtimecoding/soil/pkg/log/logger"

type Instrument interface {
	Logger() *logger.Logger
	Recorder() Recorder
	Reporter() Reporter
}
