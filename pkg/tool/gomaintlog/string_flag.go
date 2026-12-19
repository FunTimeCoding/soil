package gomaintlog

import "github.com/spf13/cobra"

func stringFlag(
	o *cobra.Command,
	name string,
) string {
	result, e := o.Flags().GetString(name)
	cobra.CheckErr(e)

	return result
}
