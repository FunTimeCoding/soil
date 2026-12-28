package named_type

import "go/types"

func Owner(f *types.Func) *types.Named {
	s, okay := f.Type().(*types.Signature)

	if !okay || s.Recv() == nil {
		return nil
	}

	return Named(s.Recv().Type())
}
