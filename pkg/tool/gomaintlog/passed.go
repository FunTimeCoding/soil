package gomaintlog

import "github.com/spf13/cobra"

func passed(
	o *cobra.Command,
	name string,
) *string {
	if !o.Flags().Changed(name) {
		return nil
	}

	result := stringFlag(o, name)

	return &result
}
