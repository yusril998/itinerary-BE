package utils

import (
	"encoding/json"
	"strings"
)

// StructToString converts a struct to a JSON string.
func StructToString(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	jsonStr := string(b)
	jsonStr = strings.ReplaceAll(jsonStr, "\\", "")
	return jsonStr, nil
}
