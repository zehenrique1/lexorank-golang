package lexorank

import "sort"

// Item represents a sample data structure that contains a lexorank field.
// This struct demonstrates how to integrate lexorank into your own data types.
type Item struct {
	ID        int    // Unique identifier for the item
	Name      string // Display name or title of the item
	RankOrder string // LexoRank value in "bucket|position" format
}

// SortLexoRanksStruct sorts a slice of Item structs by their RankOrder field.
// This function demonstrates how to sort structured data using lexorank values.
// The sorting is done first by bucket (numerically), then by position (lexicographically).
//
// Parameters:
//   items - slice of Item structs to sort
//
// Note: This function modifies the slice in-place
//
// Example:
//   items := []Item{
//     {ID: 1, Name: "First", RankOrder: "1|B"},
//     {ID: 2, Name: "Second", RankOrder: "1|A"},
//     {ID: 3, Name: "Third", RankOrder: "2|A"},
//   }
//   SortLexoRanksStruct(items)
//   // Result: items will be sorted as [Second, First, Third]
func SortLexoRanksStruct(items []Item) {
	sort.Slice(items, func(i, j int) bool {
		bucketI, posI, _ := parseBucketPosition(items[i].RankOrder)
		bucketJ, posJ, _ := parseBucketPosition(items[j].RankOrder)
		if bucketI != bucketJ {
			return bucketI < bucketJ
		}
		return posI < posJ
	})
}
