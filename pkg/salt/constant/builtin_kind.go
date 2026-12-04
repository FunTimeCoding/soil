package constant

type BuiltinKind int

const (
	BuiltinGrains BuiltinKind = iota
	BuiltinPillar
	BuiltinSalt
	BuiltinGrainsGet
	BuiltinPillarGet
	BuiltinFloat
	BuiltinInteger
	BuiltinDefault
	BuiltinLength
	BuiltinLower
	BuiltinUpper
	BuiltinString
	BuiltinDefined
	BuiltinUndefined
	BuiltinNone
	BuiltinMatch
	BuiltinGet
	BuiltinStartsWith
	BuiltinEndsWith
	BuiltinStrip
)

var (
	ContextNames = map[string]BuiltinKind{
		"grains": BuiltinGrains,
		"pillar": BuiltinPillar,
		"salt":   BuiltinSalt,
	}
	SaltFunctions = map[string]BuiltinKind{
		"grains.get": BuiltinGrainsGet,
		"pillar.get": BuiltinPillarGet,
	}
	Filters = map[string]BuiltinKind{
		"float":   BuiltinFloat,
		"int":     BuiltinInteger,
		"default": BuiltinDefault,
		"d":       BuiltinDefault,
		"length":  BuiltinLength,
		"count":   BuiltinLength,
		"lower":   BuiltinLower,
		"upper":   BuiltinUpper,
		"string":  BuiltinString,
	}
	Tests = map[string]BuiltinKind{
		"defined":   BuiltinDefined,
		"undefined": BuiltinUndefined,
		"none":      BuiltinNone,
		"match":     BuiltinMatch,
	}
	Methods = map[string]BuiltinKind{
		"get":        BuiltinGet,
		"startswith": BuiltinStartsWith,
		"endswith":   BuiltinEndsWith,
		"lower":      BuiltinLower,
		"upper":      BuiltinUpper,
		"strip":      BuiltinStrip,
	}
	MutatingMethods   = []string{
		"append",
		"extend",
		"insert",
		"pop",
		"remove",
		"clear",
		"update",
		"setdefault",
		"popitem",
		"sort",
		"reverse",
		"add",
		"discard",
	}
	SaltArguments     = []string{"key", "default", "delimiter"}
	FilterArguments   = []string{"default_value", "boolean", "default", "base"}
	TestArguments     = []string{"ignorecase", "multiline"}
	DictionaryMethods = []string{
		"get",
		"items",
		"keys",
		"values",
		"copy",
		"update",
		"pop",
		"setdefault",
	}
)
