package preposition_name

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"golang.org/x/tools/go/packages"
)

func Check(
	p *packages.Package,
	results *output.Results,
	faces *face.Set,
) {
	for _, f := range Findings(p, faces) {
		results.AddConcern(
			concern.NewPosition(
				"preposition_name",
				fmt.Sprintf(
					"%s carries %q - a preposition stands where the owner went missing (see doc/ai/spec/naming/preposition/README.md)",
					f.Name,
					f.Word,
				),
				f.Position(),
			),
		)
	}
}
