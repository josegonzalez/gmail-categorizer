package stats

import "slices"

// sortItems sorts items by compare, reversed when desc is set. The items come
// from maps, which have no fixed order, so compare must never treat two
// different items as equal or their order would change from run to run.
func sortItems[T any](items []T, compare func(a, b T) int, desc bool) {
	slices.SortFunc(items, func(a, b T) int {
		if desc {
			return compare(b, a)
		}
		return compare(a, b)
	})
}
