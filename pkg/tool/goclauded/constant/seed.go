package constant

import "fmt"

const (
	ListSeeds   = "list_seeds"
	ReorderSeed = "reorder_seed"

	SeedsTitle      = "Seeds"
	SeedsPath       = "/seeds"
	SeedReorderPath = "/seeds/reorder"

	Seeds       = "seeds"
	SeedsRecent = "seeds-recent"

	SortParameter = "sort"
	SortModified  = "modified"
	NameParameter = "name"
	ItemParameter = "item"

	SeedTableClass  = "seed-table"
	SeedPathClass   = "seed-path"
	SeedOrderMark   = "seed-order"
	DragHandleClass = "drag-handle"

	SortableSource = "https://cdn.jsdelivr.net/npm/sortablejs@1.15.6/Sortable.min.js"
)

const sortableScriptFormat = `
htmx.onLoad(function(content) {
	var sortables = content.querySelectorAll("#seed-order");
	for (var i = 0; i < sortables.length; i++) {
		var sortable = sortables[i];
		var instance = new Sortable(sortable, {
			animation: 150,
			ghostClass: 'sortable-ghost',
			chosenClass: 'sortable-chosen',
			handle: '.drag-handle',
			onEnd: function (evt) {
				var items = evt.from.querySelectorAll('input[name="item"]');
				var ids = Array.from(items).map(function(i) { return i.value; });
				htmx.ajax('POST', '%s', {
					values: { item: ids },
					swap: 'none'
				});
			}
		});
	}
});
`

var SortableScript = fmt.Sprintf(sortableScriptFormat, SeedReorderPath)
