package symbol_locator

import (
	"fmt"
	"go/token"
)

func TakenMessage(
	set *token.FileSet,
	name string,
	at token.Pos,
) string {
	position := set.Position(at)

	return fmt.Sprintf(
		"%s is taken at %s:%d",
		name,
		position.Filename,
		position.Line,
	)
}
