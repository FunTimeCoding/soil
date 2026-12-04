package constant

type ValueKind int

const (
	ValueKindString ValueKind = iota
	ValueKindNumber
	ValueKindBoolean
	ValueKindNone
	ValueKindList
	ValueKindDictionary
	ValueKindUndefined
	ValueKindFailed
	ValueKindUnknown
)
