package util

import "sort"

// SliceRemoveIndexes removes elements from a slice at the specified indexes.
// The order of indexes does not matter, and out-of-bounds indexes are ignored.
func SliceRemoveIndexes[T any](s []T, indexes ...int) []T {
	if len(indexes) == 0 {
		return s
	}

	// Remove duplicate indexes and sort them
	sort.Ints(indexes)
	lastIndex := -1
	uniqueIndexes := indexes[:0]
	for _, i := range indexes {
		if i != lastIndex {
			uniqueIndexes = append(uniqueIndexes, i)
			lastIndex = i
		}
	}

	// Ensure indexes are within bounds
	validIndexes := uniqueIndexes[:0]
	for _, i := range uniqueIndexes {
		if i >= 0 && i < len(s) {
			validIndexes = append(validIndexes, i)
		}
	}

	if len(validIndexes) == 0 {
		return s
	}

	// Create a new slice by omitting elements at the specified indexes
	result := make([]T, 0, len(s)-len(validIndexes))
	prevIndex := 0
	for _, i := range validIndexes {
		result = append(result, s[prevIndex:i]...)
		prevIndex = i + 1
	}
	result = append(result, s[prevIndex:]...)

	return result
}

func SliceRemoveIndex[T any](s []T, index int) []T {
	return append(s[:index], s[index+1:]...)
}

// SliceContainsAll checks if all elements of subset are present in the superset.
// T must be a comparable type.
func SliceContainsAll[T comparable](superset, subset []T) bool {
	if len(subset) > len(superset) {
		return false
	}

	// Create a map for fast lookups in the superset.
	supersetMap := make(map[T]struct{}, len(superset))
	for _, item := range superset {
		supersetMap[item] = struct{}{}
	}

	// Check if every element of the subset exists in the superset map.
	for _, item := range subset {
		if _, found := supersetMap[item]; !found {
			return false
		}
	}

	return true
}
