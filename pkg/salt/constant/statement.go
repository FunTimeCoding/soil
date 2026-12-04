package constant

const (
	TagIf            = "if"
	TagElif          = "elif"
	TagElse          = "else"
	TagEndIf         = "endif"
	TagFor           = "for"
	TagEndFor        = "endfor"
	TagSet           = "set"
	TagMacro         = "macro"
	TagEndMacro      = "endmacro"
	TagInclude       = "include"
	TagImport        = "import"
	TagFrom          = "from"
	TagDo            = "do"
	KeywordAs        = "as"
	KeywordWith      = "with"
	KeywordWithout   = "without"
	KeywordContext   = "context"
	KeywordIgnore    = "ignore"
	KeywordMissing   = "missing"
	KeywordRecursive = "recursive"
	SaltImportPrefix = "import_"
)

var (
	SaltImportConverters = []string{"yaml", "json", "text"}
	UnsupportedTags      = []string{
		"with",
		"call",
		"filter",
		"block",
		"extends",
		"raw",
		"break",
		"continue",
		"autoescape",
		"trans",
		"print",
		"profile",
		"load_yaml",
		"load_json",
		"load_text",
	}
)
