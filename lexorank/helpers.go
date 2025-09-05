package lexorank

import "errors"

// Error definitions for lexorank operations
var (
	// ErrRankFormatInvalid is returned when a rank string doesn't follow the expected "bucket|position" format
	ErrRankFormatInvalid = errors.New("invalid rank format")

	// ErrNoSpaceForNewRank is returned when there's no space to create a new rank between two given ranks
	ErrNoSpaceForNewRank = errors.New("no space for new rank between the given ranks")

	// ErrEmptyRanks is returned when no ranks are provided to a function that requires them
	ErrEmptyRanks = errors.New("no ranks sended")
)

// rankToString converts a LexoRank struct to its string representation.
// The format is "bucket|position".
//
// Parameters:
//   rank - the LexoRank to convert
//
// Returns:
//   String representation in "bucket|position" format
func rankToString(rank LexoRank) string {
	return rank.Bucket + "|" + rank.Position
}

// middleCalculateRank calculates a rank that falls between two given ranks.
// This is the core algorithm for inserting items between existing items.
// If the ranks are consecutive, it appends a character to create space.
//
// Parameters:
//   first  - the first LexoRank
//   second - the second LexoRank
//
// Returns:
//   A LexoRank that sorts between the two input ranks
func middleCalculateRank(first, second LexoRank) LexoRank {
	nFirst := Base62ToInt(first.Position)
	nSecond := Base62ToInt(second.Position)

	if nFirst+1 >= nSecond {
		return LexoRank{Bucket: first.Bucket, Position: first.Position + string(base62Charset[0])}
	}
	mid := (nFirst + nSecond) / 2
	return LexoRank{Bucket: first.Bucket, Position: IntToBase62(mid)}
}
