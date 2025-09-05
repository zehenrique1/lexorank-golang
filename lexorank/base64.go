package lexorank

// IntToBase62 converts an integer to its base62 string representation.
// Base62 uses digits 0-9, uppercase A-Z, and lowercase a-z.
// This encoding provides a compact string representation for ranking positions.
//
// Parameters:
//   num - the integer to convert
//
// Returns:
//   The base62 string representation of the number
func IntToBase62(num int) string {
	if num == 0 {
		return string(base62Charset[0])
	}
	var encoded []rune
	for num > 0 {
		encoded = append([]rune{base62Charset[num%base]}, encoded...)
		num /= base
	}
	return string(encoded)
}

// Base62ToInt converts a base62 string back to its integer representation.
// This is the inverse operation of IntToBase62.
//
// Parameters:
//   str - the base62 string to convert
//
// Returns:
//   The integer value represented by the base62 string
func Base62ToInt(str string) int {
	var num int
	for _, c := range str {
		num *= base
		for i, v := range base62Charset {
			if c == v {
				num += i
				break
			}
		}
	}
	return num
}
