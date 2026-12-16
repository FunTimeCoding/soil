package constant

const (
	TagConditional          = "if"
	TagAlternativeCondition = "elif"
	TagAlternative          = "else"
	TagConditionalEnd       = "endif"
	TagLoop                 = "for"
	TagLoopEnd              = "endfor"
	TagAssignment           = "set"
	TagMacro                = "macro"
	TagMacroEnd             = "endmacro"
	TagInclude              = "include"
	TagImport               = "import"
	TagSelectiveImport      = "from"
	TagExpressionStatement  = "do"
	KeywordAlias            = "as"
	KeywordInclusion        = "with"
	KeywordExclusion        = "without"
	KeywordContext          = "context"
	KeywordIgnore           = "ignore"
	KeywordMissing          = "missing"
	KeywordRecursive        = "recursive"
	SaltImportPrefix        = "import_"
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
