package golinkace

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/golinkace/command_context"
	"github.com/funtimecoding/soil/pkg/tool/golinkace/constant"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/face"
	"github.com/spf13/cobra"
)

func New(
	v face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	c := command_context.New(v, t)
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(links(c))
	result.AddCommand(lists(c))
	result.AddCommand(tags(c))
	result.AddCommand(search(c))
	result.AddCommand(searchList(c))
	result.AddCommand(searchTag(c))
	result.AddCommand(createLink(c))
	result.AddCommand(createList(c))
	result.AddCommand(createTag(c))
	result.AddCommand(edit(c))
	result.AddCommand(editList(c))
	result.AddCommand(editTag(c))
	result.AddCommand(editNote(c))
	result.AddCommand(appendTag(c))
	result.AddCommand(removeTag(c))
	result.AddCommand(appendList(c))
	result.AddCommand(removeList(c))
	result.AddCommand(deleteList(c))
	result.AddCommand(deleteTag(c))
	result.AddCommand(deleteNote(c))
	result.AddCommand(deleteBranch(c))
	result.AddCommand(deleteLink(c))
	result.AddCommand(notes(c))
	result.AddCommand(addNote(c))

	return result
}
