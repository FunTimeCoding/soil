package gojellyfin

import (
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/client"
	"github.com/spf13/cobra"
)

func search(x *Context) *cobra.Command {
	var types string
	var page int
	var pageSize int
	result := &cobra.Command{
		Use:   "search <term>",
		Short: "Search items",
		Args:  cobra.ExactArgs(1),
		Run: func(
			c *cobra.Command,
			arguments []string,
		) {
			p := &client.SearchItemsParams{Q: arguments[0]}

			if types != "" {
				p.Types = &types
			}

			if page > 0 {
				p.Page = &page
			}

			if pageSize > 0 {
				p.PageSize = &pageSize
			}

			x.Terminal.EmitValue(x.Client.SearchItems(c.Context(), p))
		},
	}
	result.Flags().StringVar(&types, "types", "", "comma-separated item types")
	result.Flags().IntVar(&page, "page", 0, "result page")
	result.Flags().IntVar(&pageSize, "page-size", 0, "results per page")

	return result
}
