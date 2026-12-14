package alert_log

type Logs struct {
	Named  bool
	Pod    bool
	Events []*Event
	Lines  []*Line
}
