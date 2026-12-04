package constant

type EdgeKind int

const (
	EdgeKindState EdgeKind = iota
	EdgeKindInclude
	EdgeKindRequisite
	EdgeKindFile
	EdgeKindTemplate
)

var EdgeKindNames = map[EdgeKind]string{
	EdgeKindState:     "state",
	EdgeKindInclude:   "include",
	EdgeKindRequisite: "requisite",
	EdgeKindFile:      "file",
	EdgeKindTemplate:  "template",
}
