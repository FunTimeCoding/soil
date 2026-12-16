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
	FactsArgument       = "facts"
	FactsUsage          = "Facts snapshots, one JSON file per master (master, time taken, collected grain names, grains and pillar per minion); with them, answers follow each minion's render"
	BaseArgument        = "base"
	BaseUsage           = "Roots of the base tree, before the change, in the same order as --directory"
)

const (
	OrphansDescription = "Report states and files no live top.sls entry reaches. Jinja is read conservatively: every branch counts, and a templated include makes its matches possible, never orphaned. Dangling includes and file references are listed from every state, reached or not."
	CompareDescription = "Compare the base tree, before a change (--base), with the head tree carrying it (--directory): states and files deleted, anything that lost its reach, and any missing state, unreached state or file, or dangling include or file reference the change introduced. clean is true when the change only removed what nothing used. With --facts, both trees are walked per minion: states a minion's render loses or gains and states that newly fail are listed, clean asks that no render changes instead of that no state loses reach, and the report names the snapshots it rests on."
	OwnedDescription   = "List the files that go with the given states: their .sls files, shadowed twins included, and every file below their directories that no other state and no live pillar names. A name ending in .* stands for that state and every state below it."
	WhyDescription     = "Report whether a state is reached, possible or unreached, and the shortest include chain from each top.sls entry that reaches it, dead environments included. With --facts, also how many minions render the state, and per chain whether its top entry holds for no minion, which of its links fire for no minion and which of its states fail for every minion rendering them."
	TraceDescription   = "Report every state and file one top.sls target brings in, across environments, and which of them nothing else would reach once the target is removed."
)
