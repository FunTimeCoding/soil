package gotechnitium

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/technitium"
	"github.com/spf13/cobra"
)

func deleteRecord(c *technitium.Client) *cobra.Command {
	var recordType string
	var value string
	result := &cobra.Command{
		Use:   "delete-record [domain]",
		Short: "Delete a DNS record",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			c.MustDeleteRecord(o.Context(), arguments[0], recordType, value)
			console.Format(
				"deleted: %s %s %s\n",
				arguments[0],
				recordType,
				value,
			)
		},
	}
	result.Flags().StringVar(
		&recordType,
		"type",
		"A",
		"record type (A, AAAA, CNAME, PTR, TXT)",
	)
	result.Flags().StringVar(&value, "value", "", "record value to delete")
	errors.PanicOnError(result.MarkFlagRequired("value"))

	return result
}
