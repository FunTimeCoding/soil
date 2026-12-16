package show

import "time"

type Result struct {
	LoadState     string
	ActiveState   string
	SubState      string
	Result        string
	ActiveEnter   time.Time
	ExecMainStart time.Time
	ExecMainExit  time.Time
}
