package lexorank

import (
	"strings"
)

// BeforeRank generates a rank that comes before the given rank.
// It decrements the position value to create a rank that sorts earlier.
// If the position is 0, it returns an empty position.
//
// Parameters:
//
//	rank - the reference LexoRank
//
// Returns:
//
//	A LexoRank that sorts before the input rank
func BeforeRank(rank LexoRank) LexoRank {
	num := Base62ToInt(rank.Position)
	if num == 0 {
		return LexoRank{Bucket: rank.Bucket, Position: ""}
	}
	return LexoRank{Bucket: rank.Bucket, Position: IntToBase62(num - 1)}
}

// AfterRank generates a rank that comes after the given rank.
// It increments the position value to create a rank that sorts later.
//
// Parameters:
//
//	rank - the reference LexoRank
//
// Returns:
//
//	A LexoRank that sorts after the input rank
func AfterRank(rank LexoRank) LexoRank {
	num := Base62ToInt(rank.Position)
	return LexoRank{Bucket: rank.Bucket, Position: IntToBase62(num + 1)}
}

// ParseLexoRank parses a rank string into a LexoRank struct.
// The expected format is "bucket|position".
//
// Parameters:
//
//	s - the rank string to parse
//
// Returns:
//
//	A pointer to LexoRank struct, or an error if the format is invalid
func ParseLexoRank(s string) (*LexoRank, error) {
	parts := strings.Split(s, "|")
	if len(parts) == 2 {
		return &LexoRank{Bucket: parts[0], Position: parts[1]}, nil
	}

	return nil, ErrRankFormatInvalid
}
