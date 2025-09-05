// Package lexorank implements the LexoRank algorithm for ordering items in sortable lists.
// LexoRank is a ranking system that allows for efficient insertion of items at any position
// in an ordered list without requiring renumbering of existing items.
//
// The implementation uses a bucket|position format where:
// - bucket: integer identifying the logical group or section
// - position: base62-encoded string representing the position within the bucket
//
// Example usage:
//
//	rank := FirstRank("1")           // Creates first rank in bucket "1"
//	next, _ := NextRank(rank)        // Gets next rank after current
//	between, _ := BetweenRanks(rank, next) // Creates rank between two existing ranks
package lexorank

// base62Charset contains the characters used for base62 encoding.
// Uses digits 0-9, uppercase A-Z, and lowercase a-z for a total of 62 characters.
var base62Charset = []rune("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz")

// base represents the base62 number system (62 characters).
var base = 62

// LexoRank represents a composite rank with bucket and position.
// The format is "bucket|position" where bucket is a string identifier
// and position is a base62-encoded position value.
type LexoRank struct {
	Bucket   string // Bucket identifier (e.g., "1", "2", "A")
	Position string // Base62-encoded position within the bucket
}

// FirstRank creates the first rank in the specified bucket.
// This is typically used when creating the first item in a new bucket.
//
// Parameters:
//   bucket - the bucket identifier as a string
//
// Returns:
//   A string representation of the first rank in format "bucket|0"
func FirstRank(bucket string) string {
	return rankToString(LexoRank{Bucket: bucket, Position: IntToBase62(0)})
}

// NextRank generates the next rank after the given rank.
// This creates a new rank that will sort after the provided rank.
//
// Parameters:
//   rank - the current rank in "bucket|position" format
//
// Returns:
//   The next rank as a string, or an error if the rank format is invalid
func NextRank(rank string) (string, error) {
	lr, err := ParseLexoRank(rank)
	if err != nil {
		return "", err
	}
	return rankToString(AfterRank(*lr)), nil
}

// PrevRank generates the previous rank before the given rank.
// This creates a new rank that will sort before the provided rank.
//
// Parameters:
//   rank - the current rank in "bucket|position" format
//
// Returns:
//   The previous rank as a string, or an error if the rank format is invalid
func PrevRank(rank string) (string, error) {
	lr, err := ParseLexoRank(rank)
	if err != nil {
		return "", err
	}
	return rankToString(AfterRank(*lr)), nil
}

// BetweenRanks generates a rank that sorts between two given ranks.
// This is the core function for inserting items at any position in an ordered list.
// If only one rank is provided, it generates before or after that rank.
//
// Parameters:
//   first  - the first rank in "bucket|position" format (can be empty)
//   second - the second rank in "bucket|position" format (can be empty)
//
// Returns:
//   A rank that sorts between the two input ranks, or an error if invalid
func BetweenRanks(first, second string) (string, error) {
	if first == "" && second == "" {
		return "", ErrRankFormatInvalid
	} else if first != "" && second != "" {
		fistRank, err := ParseLexoRank(first)
		if err != nil {
			return "", err
		}

		secondRank, err := ParseLexoRank(second)
		if err != nil {
			return "", err
		}
		return rankToString(middleCalculateRank(*fistRank, *secondRank)), nil
	} else if first == "" {
		secondRank, err := ParseLexoRank(second)
		if err != nil {
			return "", err
		}
		return rankToString(BeforeRank(*secondRank)), nil
	} else if second == "" {
		fistRank, err := ParseLexoRank(first)
		if err != nil {
			return "", err
		}
		return rankToString(AfterRank(*fistRank)), nil
	}

	return "", ErrEmptyRanks
}
