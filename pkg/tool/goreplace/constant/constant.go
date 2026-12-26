package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"goreplace",
	"Apply search/replace blocks from stdin to one file, or to several files named by <<<<<<< FILE lines, all or none",
	"goreplace [FILE]",
)

const (
	Failed        = "nothing written\n%s"
	FileFailed    = "%s:\n%s"
	BlockHeader   = "@@ block %d, line %d"
	FileHeader    = "=== %s"
	Applied       = "%s: %d blocks applied, %d replacements"
	DryRunApplied = "%s: %d blocks, %d replacements would apply (dry run, nothing written)"
	RemovedPrefix = "-"
	AddedPrefix   = "+"

	FileMarker  = "<<<<<<< FILE "
	FileFirst   = "line %d: with no FILE argument, start with <<<<<<< FILE <path>"
	FileTwice   = "line %d: %s is named twice - put all its blocks under one FILE line"
	FileUnnamed = "line %d: <<<<<<< FILE needs a path"
	NoFiles     = "no <<<<<<< FILE lines on stdin and no FILE argument"
)
