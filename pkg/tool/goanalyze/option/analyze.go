package option

import "io"

type Analyze struct {
	Root     string
	Comment  bool
	Full     bool
	Index    string
	Patterns []string
	Notice   io.Writer
}
