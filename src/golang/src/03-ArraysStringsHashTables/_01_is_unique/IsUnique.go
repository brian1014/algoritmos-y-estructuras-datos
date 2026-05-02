package isunique

const NUMBER_OF_CHARS = 128

func IsUnique(s string) bool {
	if len(s) > NUMBER_OF_CHARS {
		return false
	}

	charSet := make(map[rune]struct{})

	for _, char := range s {
		if _, exists := charSet[char]; exists {
			return false
		}

		charSet[char] = struct{}{}
	}

	return true
}
