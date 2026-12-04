package list_header

func New(
	indent int,
	requisite string,
	incoming bool,
	module string,
) *Header {
	return &Header{
		Indent:    indent,
		Requisite: requisite,
		Incoming:  incoming,
		Module:    module,
	}
}
