package utils

import (
	"regexp"
	"strings"
)

var nonAlnumRegex = regexp.MustCompile(`[^a-z0-9]+`)

func NormalizePlaceKey(name string, city string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	c := strings.ToLower(strings.TrimSpace(city))

	n = nonAlnumRegex.ReplaceAllString(n, "-")
	c = nonAlnumRegex.ReplaceAllString(c, "-")

	n = strings.Trim(n, "-")
	c = strings.Trim(c, "-")

	return n + "|" + c
}

