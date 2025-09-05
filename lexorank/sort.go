package lexorank

import (
	"sort"
	"strconv"
	"strings"
)

// parseBucketPosition extracts bucket and position from a rank string.
// This is a helper function used by sorting functions to parse the rank format.
//
// Parameters:
//
//	rank - the rank string in "bucket|position" format
//
// Returns:
//
//	bucketInt - the bucket as an integer
//	position  - the position string
//	err       - error if the format is invalid
func parseBucketPosition(rank string) (bucketInt int, position string, err error) {
	parts := strings.Split(rank, "|")
	if len(parts) != 2 {
		return 0, "", ErrRankFormatInvalid
	}
	bucketInt, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", err
	}
	return bucketInt, parts[1], nil
}

// SortLexoRanksMap sorts a slice of maps by their lexorank field.
// This function is useful when working with dynamic data structures like JSON objects.
// The sorting is done first by bucket (numerically), then by position (lexicographically).
//
// Parameters:
//
//	items     - slice of maps containing the data to sort
//	fieldName - the field name containing the lexorank value
//
// Note: This function modifies the slice in-place
func SortLexoRanksMap(items []map[string]interface{}, fieldName string) {
	sort.Slice(items, func(i, j int) bool {
		rankI, _ := items[i][fieldName].(string)
		rankJ, _ := items[j][fieldName].(string)

		bucketI, posI, _ := parseBucketPosition(rankI)
		bucketJ, posJ, _ := parseBucketPosition(rankJ)
		if bucketI != bucketJ {
			return bucketI < bucketJ
		}
		return posI < posJ
	})
}
