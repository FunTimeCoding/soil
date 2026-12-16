package constant

const (
	DeclarationFunction        DeclarationKind = "function"
	DeclarationMethod          DeclarationKind = "method"
	DeclarationInterfaceMethod DeclarationKind = "interface_method"
	DeclarationType            DeclarationKind = "type"
	DeclarationField           DeclarationKind = "field"
	DeclarationConstant        DeclarationKind = "constant"
	DeclarationVariable        DeclarationKind = "variable"
	DeclarationParameter       DeclarationKind = "parameter"
	DeclarationResult          DeclarationKind = "result"
	DeclarationReceiver        DeclarationKind = "receiver"
	DeclarationLocal           DeclarationKind = "local"
	DeclarationImport          DeclarationKind = "import"
	DeclarationLabel           DeclarationKind = "label"
)

const (
	UnderlyingStruct    = "struct"
	UnderlyingInterface = "interface"
)

type DeclarationKind string
