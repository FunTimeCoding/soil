package preposition_finding

import "go/token"

func (f *Finding) Position() token.Position {
	return token.Position{Filename: f.Path, Line: f.Line, Column: f.Column}
}
