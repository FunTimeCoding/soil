package ansible_event

type Outcome struct {
	Fields      map[string]any `json:"-"`
	ItemLabel   any            `json:"_ansible_item_label"`
	Verbose     bool           `json:"_ansible_verbose_always"`
	Action      string         `json:"action"`
	Changed     bool           `json:"changed"`
	Failed      bool           `json:"failed"`
	Ignored     bool           `json:"ignored"`
	Skipped     bool           `json:"skipped"`
	Unreachable bool           `json:"unreachable"`
	ReturnCode  int            `json:"rc"`
	Stdout      string         `json:"stdout"`
	Stderr      string         `json:"stderr"`
	Message     any            `json:"msg"`
	Censored    string         `json:"censored"`
	Results     []*Outcome     `json:"results"`
}
