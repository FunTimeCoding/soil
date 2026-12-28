package constant

import "time"

const (
	ProgramExtension     = ".exe"
	SettingExtension     = ".env"
	LogExtension         = ".log"
	PreviousLogExtension = ".old.log"

	LogLimit = 10 << 20

	StopWait = 30 * time.Second

	EndedUnasked = 1
)
