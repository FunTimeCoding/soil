package argument

import "os"

func (i *Instance) ParseSimple() {
	i.exitParseError(i.flags.Parse(os.Args[1:]))
}
