package snapshot_origin

import "github.com/funtimecoding/soil/pkg/salt/types/facts"

func New(f *facts.Facts) *Origin {
	return &Origin{Master: f.Master, Taken: f.Taken}
}
