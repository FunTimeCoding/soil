package argument

func (i *Instance) ParseArguments(arguments []string) error {
	if e := i.flags.Parse(arguments); e != nil {
		return e
	}

	if i.recorder != nil {
		i.recorder.BeginCommand(i.identity.Name())
	}

	return nil
}
