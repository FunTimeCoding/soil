package instrument

import "github.com/funtimecoding/soil/pkg/log/logger"

func (i *Instrument) Logger() *logger.Logger {
	return i.logger
}
