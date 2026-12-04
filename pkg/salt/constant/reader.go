package constant

import "regexp"

const (
	IncludeKey       = "include"
	NameKey          = "name"
	NamesKey         = "names"
	IdentifierModule = "id"
	SlsModule        = "sls"
	IncomingSuffix   = "_in"
	AnySuffix        = "_any"
	ListMarker       = "- "
	CommentMarker    = '#'
	PrintPlaceholder = "{{}}"
)

var (
	Requisites = []string{
		"require",
		"watch",
		"onchanges",
		"onfail",
		"prereq",
		"listen",
		"use",
	}
	BlockScalar = regexp.MustCompile(`:\s*[|>][-+0-9]*$`)
	Function    = regexp.MustCompile(`^([a-z_0-9]+)\.[a-z_0-9]+:?$`)
)
