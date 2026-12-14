package face

import "github.com/funtimecoding/soil/pkg/system/types/process_entry"

type ProcessClient interface {
	Processes() []*process_entry.Entry
}
