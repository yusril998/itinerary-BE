package utils

import (
	"strings"
	"unicode"
)

// getAppName returns the application name from environment variable
func getAppName() string {
	return GetEnv("APP_NAME", "itinerary")
}

// IsContainsAppName checks if the given string contains the application name
func IsContainsAppName(str string) bool {
	appName := getAppName()
	return strings.Contains(strings.ToLower(str), strings.ToLower(appName))
}

// IsContainsAppNameCaseSensitive checks if the given string contains the application name (case sensitive)
func IsContainsAppNameCaseSensitive(str string) bool {
	appName := getAppName()
	return strings.Contains(str, appName)
}

// ContainsAny checks if the string contains any of the given substrings
func ContainsAny(str string, substrings []string) bool {
	lowerStr := strings.ToLower(str)
	for _, substring := range substrings {
		if strings.Contains(lowerStr, strings.ToLower(substring)) {
			return true
		}
	}
	return false
}

// HasPrefix checks if the string starts with the application name
func HasAppNamePrefix(str string) bool {
	appName := getAppName()
	return strings.HasPrefix(strings.ToLower(str), strings.ToLower(appName))
}

// HasSuffix checks if the string ends with the application name
func HasAppNameSuffix(str string) bool {
	appName := getAppName()
	return strings.HasSuffix(strings.ToLower(str), strings.ToLower(appName))
}

// convertFromLeetspeak converts leetspeak characters to normal characters
func convertFromLeetspeak(str string) string {
	replacements := map[rune]rune{
		'0': 'o',
		'1': 'i',
		'3': 'e',
		'4': 'a',
		'5': 's',
		'7': 't',
		'8': 'b',
		'@': 'a',
		'!': 'i',
		'$': 's',
	}

	var result strings.Builder
	for _, char := range strings.ToLower(str) {
		if replacement, exists := replacements[char]; exists {
			result.WriteRune(replacement)
		} else {
			result.WriteRune(char)
		}
	}
	return result.String()
}

// IsContainsAppNameFuzzy checks if the given string contains the application name with fuzzy matching
// This includes leetspeak conversion and similarity matching
func IsContainsAppNameFuzzy(str string) bool {
	appName := strings.ToLower(getAppName())
	normalizedStr := convertFromLeetspeak(str)

	// Check exact match after leetspeak conversion
	if strings.Contains(normalizedStr, appName) {
		return true
	}

	// Check similarity with Levenshtein distance
	return calculateSimilarity(normalizedStr, appName) >= 0.7 // 70% similarity threshold
}

// calculateSimilarity calculates similarity between two strings using Levenshtein distance
func calculateSimilarity(s1, s2 string) float64 {
	distance := levenshteinDistance(s1, s2)
	maxLen := len(s1)
	if len(s2) > maxLen {
		maxLen = len(s2)
	}

	if maxLen == 0 {
		return 1.0
	}

	return 1.0 - float64(distance)/float64(maxLen)
}

// levenshteinDistance calculates the Levenshtein distance between two strings
func levenshteinDistance(s1, s2 string) int {
	if len(s1) == 0 {
		return len(s2)
	}
	if len(s2) == 0 {
		return len(s1)
	}

	matrix := make([][]int, len(s1)+1)
	for i := range matrix {
		matrix[i] = make([]int, len(s2)+1)
	}

	for i := 0; i <= len(s1); i++ {
		matrix[i][0] = i
	}
	for j := 0; j <= len(s2); j++ {
		matrix[0][j] = j
	}

	for i := 1; i <= len(s1); i++ {
		for j := 1; j <= len(s2); j++ { // Fixed: changed i to j in condition
			cost := 0
			if s1[i-1] != s2[j-1] {
				cost = 1
			}

			matrix[i][j] = min(
				matrix[i-1][j]+1,      // deletion
				matrix[i][j-1]+1,      // insertion
				matrix[i-1][j-1]+cost, // substitution
			)
		}
	}

	return matrix[len(s1)][len(s2)]
}

// min returns the minimum of three integers
func min(a, b, c int) int {
	if a < b && a < c {
		return a
	}
	if b < c {
		return b
	}
	return c
}

// IsContainsAppNameAdvanced checks with multiple strategies:
// 1. Exact match
// 2. Leetspeak conversion
// 3. Fuzzy matching
// 4. Partial matching with different thresholds
func IsContainsAppNameAdvanced(str string, strictMode bool) bool {
	appName := strings.ToLower(getAppName())
	inputStr := strings.ToLower(str)

	// Strategy 1: Exact match
	if strings.Contains(inputStr, appName) {
		return true
	}

	// Strategy 2: Leetspeak conversion
	normalizedStr := convertFromLeetspeak(str)
	if strings.Contains(normalizedStr, appName) {
		return true
	}

	// If strict mode, stop here
	if strictMode {
		return false
	}

	// Strategy 3: Fuzzy matching with different thresholds
	similarity := calculateSimilarity(normalizedStr, appName)

	// For shorter strings, be more lenient
	threshold := 0.7
	if len(appName) <= 5 {
		threshold = 0.6
	}

	return similarity >= threshold
}

// cleanString removes non-alphanumeric characters for better matching
func cleanString(str string) string {
	var result strings.Builder
	for _, char := range str {
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			result.WriteRune(unicode.ToLower(char))
		}
	}
	return result.String()
}

// IsContainsAppNamePattern checks using pattern matching (removing special chars)
func IsContainsAppNamePattern(str string) bool {
	appName := cleanString(getAppName())
	cleanedStr := cleanString(str)

	return strings.Contains(cleanedStr, appName)
}
