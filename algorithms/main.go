package algorithms

// Distance calculates the distance between two strings.
//
// - If both strings have the same length, it returns the Hamming Distance.
// - Otherwise, it returns the Levenshtein Distance.
//
// The function considers runes (not bytes), ensuring support for Unicode characters.
//
// Parameters:
//   - s1: first string
//   - s2: second string
//
// Returns:
//   - An integer representing the minimum edit distance.
//   - 0 if the strings are identical.
//   - A positive value corresponding to the number of operations required
//     to transform one string into the other.
func Distance(s1, s2 string) int {
	firstRune, secondRune := []rune(s1), []rune(s2)

	if len(firstRune) == len(secondRune) {
		return hammingDistance(s1, s2)
	}

	if len(firstRune) > len(secondRune) {
		firstRune, secondRune = secondRune, firstRune
	}

	lenRune1, lenRune2 := len(firstRune), len(secondRune)

	if lenRune1 == 0 {
		return lenRune2
	}
	if lenRune2 == 0 {
		return lenRune1
	}

	previous := make([]int, lenRune1+1)
	current := make([]int, lenRune1+1)

	for counterFirstRune := 0; counterFirstRune <= lenRune1; counterFirstRune++ {
		previous[counterFirstRune] = counterFirstRune
	}

	for counterSecondRune := 1; counterSecondRune <= lenRune2; counterSecondRune++ {
		current[0] = counterSecondRune

		for counterFirstRune := 1; counterFirstRune <= lenRune1; counterFirstRune++ {
			cost := 0
			if firstRune[counterFirstRune-1] != secondRune[counterSecondRune-1] {
				cost = 1
			}

			current[counterFirstRune] = min3(
				current[counterFirstRune-1]+1,     // Insertion
				previous[counterFirstRune]+1,      // Deletion
				previous[counterFirstRune-1]+cost, // Substitution
			)
		}

		previous, current = current, previous
	}

	return previous[lenRune1]
}

// min3 returns the smallest value among three integers.
func min3(a, b, c int) int {
	return min(min(a, b), c)
}

// hammingDistance calculates the Hamming Distance between two strings.
//
// The Hamming Distance is the number of positions at which the corresponding
// characters are different. This calculation is only valid for
// strings of the same length.
//
// Parameters:
//   - s1: first string
//   - s2: second string
//
// Returns:
//   - The number of positions in which the strings differ.
//   - -1 if the strings have different lengths.
func hammingDistance(s1, s2 string) int {
	firstRune, secondRune := []rune(s1), []rune(s2)

	if len(firstRune) != len(secondRune) {
		return -1
	}

	distance := 0

	for counterFirstRune := 0; counterFirstRune < len(firstRune); counterFirstRune++ {
		if firstRune[counterFirstRune] != secondRune[counterFirstRune] {
			distance++
		}
	}

	return distance
}
