package option

import "time"

type Log struct {
	Instance   string
	Container  string
	Namespace  string
	Since      time.Duration
	Route      string
	Message    string
	BodyOnly   bool
	Copyable   bool
	Containers []string
	Exclude    []string
	Limit      int
}
