package goatlassian

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlassian/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/face"
	"github.com/spf13/cobra"
)

func confluenceCommand(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.ConfluenceUsage,
		Short: "Confluence pages, comments and spaces",
	}
	result.AddCommand(searchPages(c, t))
	result.AddCommand(getPage(c, t))
	result.AddCommand(createPage(c, t))
	result.AddCommand(updatePage(c, t))
	result.AddCommand(editPage(c, t))
	result.AddCommand(deletePage(c, t))
	result.AddCommand(getPageChildren(c, t))
	result.AddCommand(getPageDraft(c, t))
	result.AddCommand(setPageStatus(c, t))
	result.AddCommand(addPageComment(c, t))
	result.AddCommand(listPages(c, t))
	result.AddCommand(listWatchedPages(c, t))
	result.AddCommand(listFavoritePages(c, t))
	result.AddCommand(listSpaces(c, t))

	return result
}
