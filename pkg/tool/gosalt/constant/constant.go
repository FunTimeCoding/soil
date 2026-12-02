package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New("gosalt", "Salt state tree CLI", "gosalt <command>")

const (
	DirectoryArgument   = "directory"
	DirectoryUsage      = "Roots of one salt environment in the master's order, comma separated or repeated; the first root holding a file wins, top.sls included"
	EnvironmentArgument = "environment"
	EnvironmentUsage    = "Environments the master serves, comma separated; top.sls blocks for any other are dead"
	PillarArgument      = "pillar"
	PillarUsage         = "Pillar roots in the master's order; salt:// files their live pillar names count as used"
	BeforeArgument      = "before"
	BeforeUsage         = "Roots of the tree before the change, in the same order as --directory"
)

const (
	OrphansDescription = "Report states and files no live top.sls entry reaches. Jinja is read conservatively: every branch counts, and a templated include makes its matches possible, never orphaned. Dangling includes and file references are listed from every state, reached or not."
	CompareDescription = "Compare the tree before a change (--before) with the tree after it (--directory): states and files deleted, anything that lost its reach, and any missing state, unreached state or file, or dangling include or file reference the change introduced. clean is true when the change only removed what nothing used."
	OwnedDescription   = "List the files that go with the given states: their .sls files, shadowed twins included, and every file below their directories that no other state and no live pillar names. A name ending in .* stands for that state and every state below it."
	WhyDescription     = "Report whether a state is reached, possible or unreached, and the shortest include chain from each top.sls entry that reaches it, dead environments included."
	TraceDescription   = "Report every state and file one top.sls target brings in, across environments, and which of them nothing else would reach once the target is removed."
)
